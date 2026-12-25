# Plan global — GreeZe-Email : SES + Sandbox + Billing + Délivrabilité

Base = fork Posta (Go). On **greffe**, on ne réécrit pas. 4 chantiers, un seul plan,
exécuté dans l'ordre des dépendances.

## Objectif

Plateforme email SaaS multi-tenant (transactionnel + marketing + inbound/support)
pour concurrencer Brevo / Mailgun / Mailtrap, avec **AWS SES** comme transport d'envoi.

---

## Constat d'ancrage (existant réutilisé)

- Envoi centralisé via `sender.Send(srv, ...)` appelé en 4 endroits :
  - `internal/worker/handler.go:278` (chemin principal)
  - `internal/services/email/service.go:816` (envoi direct)
  - `internal/services/retry/worker.go:217` (retry)
  - `internal/services/notification/service.go:161` (notifs internes)
- Failover + circuit breaker : `internal/services/email/failover.go` (`SendWithFailover`).
- Pipeline bounce/complaint → suppression : `internal/models/bounce.go`,
  `internal/models/suppression.go`, setting `BounceAutoSuppress`.
- Construction MIME (`buildMessage`) + DKIM `stamper` + tracking déjà en place.
- Quotas/limites : `internal/services/plan/service.go` (`CheckQuota`) — mais **aucune**
  intégration paiement/facturation/metering.

**Principe directeur :** SES s'insère comme un *type de transport* sur le `SMTPServer`
existant. Zéro réécriture du routage, du failover, du bounce-handling.

---

## Dépendances externes à valider (préalable)

| Besoin | Dépendance | Chantier |
|---|---|---|
| Envoi + events SES | `aws-sdk-go-v2` (`sesv2`, `sns`) | A, D |
| Paiement | `stripe-go` | C |
| Spam score (sandbox) | **décision** : rspamd/SpamAssassin sur le VPS (via API) vs lib Go | B |

> Aucune dépendance ajoutée sans feu vert explicite.

---

## CHANTIER A — Transport SES natif *(socle, en premier)*

Insère SES comme *type de transport* sur le `SMTPServer` existant → réutilise failover,
circuit breaker, bounce-handling.

- **A1. Abstraction transport.** Interface `Transport{Send(...)}` dans `email`
  (`*SMTPSender` l'implémente déjà). Champ `Type: smtp|ses` +
  `SESRegion/SESConfigSet/SESIPPoolName` sur `models/smtp_server.go` (défaut `smtp` →
  existant inchangé). Dispatcher injecté aux 4 appelants.
- **A2. `SESSender`.** Réutilise `buildMessage(...)` → `sesv2 SendEmail` (Raw). Mappe
  erreurs → `*SendError` existant.
- **A3. Ingest SNS.** Route `POST /webhooks/ses/sns` (vérif signature + subscription).
  Mappe Bounce/Complaint/Delivery/Open/Click → réutilise la logique aval de
  `bounce_webhook_handler.go` + service `tracking`. Idempotence par `MessageID`.
- **A4. Onboarding DKIM par domaine.** `services/domain` : `CreateEmailIdentity`,
  3 CNAME DKIM + SPF/DMARC, vérif DNS via cron existant.

## CHANTIER B — Sandbox de test (Mailtrap) *(nouveau service)*

Le différenciateur Mailtrap : **capturer sans envoyer**.

- **B1.** Nouveau transport `Type: sandbox` → le Dispatcher (A1) n'envoie pas, il
  **persiste** le message dans une table `sandbox_message` (scopée workspace).
- **B2.** Service `sandbox` + handlers : lister/lire messages capturés, **preview HTML**,
  rendu source brut, inspection headers/DKIM/SPF.
- **B3.** **Spam score** : appel à rspamd/SpamAssassin (VPS) → score + règles déclenchées.
- **B4.** UI « Testing inbox » dans `web/`. Credentials SMTP de test dédiés par workspace.

## CHANTIER C — Billing / paiement *(par-dessus `plan`)*

- **C1.** Modèles `subscription`, `invoice`, `usage_record` (metering) à côté de `plan.go`.
- **C2.** Metering : incrémenter l'usage à chaque envoi (hook dans le Dispatcher A1) →
  agrégation périodique (cron existant).
- **C3.** Intégration `stripe-go` : checkout, webhooks Stripe (`POST /webhooks/stripe`),
  sync statut abonnement → `plan`/quota existants.
- **C4.** UI facturation + enforcement : `CheckQuota` existant bloque au dépassement.

## CHANTIER D — Suite délivrabilité avancée

- **D1. Warmup auto.** Throttling progressif par IP pool SES (`SESIPPoolName`, config sets).
- **D2. Monitoring réputation.** Agrégation des events SNS (bounce/complaint rates) par
  tenant/domaine → alertes avant seuils AWS (évite la suspension SES).
- **D3. Agrégation DMARC.** Endpoint de réception des rapports DMARC (RUA) → parsing XML
  → dashboard.
- **D4. (optionnel) Seed list / inbox placement.** À chiffrer séparément.

---

## Ordre d'exécution (dépendances)

```
A1 → A2 → A3 → A4        (socle SES, chaque étape testable)
  ├─ B (sandbox)         dépend de A1 (le Dispatcher)
  ├─ C (billing)         dépend de A1 (hook metering)
  └─ D (délivrabilité)   dépend de A3 (events SNS)
```

A **doit** passer en premier (tout en dépend). B, C, D s'enchaînent ensuite, indépendants.

## Migrations DB (toutes additives)

| Chantier | Migration |
|---|---|
| A | colonnes sur `smtp_server` |
| B | table `sandbox_message` |
| C | `subscription`, `invoice`, `usage_record` |
| D | `dmarc_report`, compteurs réputation |

Aucune suppression de colonne/table.

## Jalons vérifiables

| Chantier | Vérif concrète |
|---|---|
| A | mail transactionnel parti via SES ; bounce SES simulé → `Suppression` créée ; domaine DKIM vérifié |
| B | mail vers sandbox → capturé, non envoyé, preview + spam score affichés |
| C | checkout Stripe test → abonnement actif, dépassement quota bloqué |
| D | taux bounce par tenant visible ; rapport DMARC parsé |

## Risques

- **SES sandbox AWS** (200/j) → hausse de quota à demander tôt (hors code).
- **A3 critique** : sans ingest events, risque suspension SES.
- **Spam score (B3)** : dépend d'un service externe (rspamd) sur le VPS — décision requise.
- **Billing (C)** : les webhooks Stripe exigent idempotence + vérif signature stricte.

---

## Couverture vs besoin

Le plan amène la plateforme à ~100% du périmètre visé :
transactionnel, marketing/campagnes, inbound/support, multi-tenant, sandbox de test,
facturation et suite délivrabilité. (SDKs officiels exclus du périmètre par décision.)

Voir aussi : [user-flows.md](user-flows.md).
