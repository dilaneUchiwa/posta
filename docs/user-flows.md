# GreeZe-Email — User Flows

Flows utilisateurs de la plateforme (base Posta + chantiers SES / Sandbox / Billing / Délivrabilité).
Diagrammes en Mermaid — rendu dans l'aperçu Markdown de VSCode.

## Personas

| Persona | Rôle | Usage dominant |
|---|---|---|
| Développeur | Intègre l'envoi dans son app | Transactionnel (API/SMTP) |
| Destinataire | Reçoit les emails | — (hors compte) |
| Marketeur | Campagnes & contacts | Marketing |
| Agent support | Traite les entrants | Inbound/Support |
| Admin | Tenant, équipe, facturation | SaaS / Billing |
| Testeur / QA | Vérifie avant prod | Sandbox (Mailtrap-like) |

---

## 1. Développeur — Onboarding & envoi transactionnel

```mermaid
flowchart TD
    A[Inscription / rejoint un workspace] --> B[Ajoute son domaine]
    B --> C{{GreeZe génère<br/>3 CNAME DKIM + SPF + DMARC}}
    C --> D[Copie les records chez son registrar]
    D --> E[Vérif DNS auto - cron]
    E --> F[Domaine Verified + identité SES créée]
    F --> G[Génère une API key scopée workspace]
    G --> H{Choix d'intégration}
    H -->|API REST| I["POST /emails<br/>{from, to, subject, html, template?}"]
    H -->|SMTP relay| J[Credentials SMTP dédiés]
    I --> K[File / queue]
    J --> K
    K --> L[Worker + Dispatcher<br/>failover / circuit breaker]
    L -->|type = ses| M[AWS SES] --> N[📬 Destinataire]
    L -->|type = sandbox| O[Sandbox : capture sans envoi]
```

---

## 2. Développeur — Feedback loop (événements)

```mermaid
flowchart TD
    SES[AWS SES] -->|Delivery / Open / Click / Bounce / Complaint| SNS[SNS]
    SNS -->|POST /webhooks/ses/sns<br/>signature vérifiée, idempotent| ING[GreeZe — Ingest events]
    ING --> DEL[Delivered]
    ING --> OC[Open / Click]
    ING --> BC[Bounce dur / Complaint]
    DEL --> ANA[Analytics]
    OC --> TRK[Tracking]
    BC --> SUP[Suppression AUTO<br/>protège la réputation]
    ANA --> OUT[Retour au dev]
    TRK --> OUT
    SUP --> OUT
    OUT --> API["GET /emails/{id}/events"]
    OUT --> DASH[Dashboard temps réel]
    OUT --> WH[Webhook sortant vers son app 🖥️]
```

---

## 3. Développeur — Workflow de test (Sandbox / Mailtrap-like)

```mermaid
flowchart TD
    A[App du dev] -->|SMTP credentials sandbox| B[GreeZe]
    B --> C[Testing Inbox<br/>capturé, JAMAIS envoyé]
    C --> D[📧 preview HTML rendu]
    C --> E[📄 source brute + headers]
    C --> F[🔐 check DKIM / SPF / DMARC]
    C --> G[🛡️ spam score + règles]
    D --> H{QA validée ?}
    E --> H
    F --> H
    G --> H
    H -->|oui| I[Bascule sur credentials PROD] --> J[Envoi réel via SES]
    H -->|non| A
```

---

## 4. Utilisateur final — Destinataire de l'email

```mermaid
flowchart TD
    R[📬 Reçoit l'email signé DKIM, délivré par SES]
    R --> O[Ouvre - pixel]
    R --> C[Clique un lien]
    R --> U[Clique Se désabonner]
    R --> S[Marque Spam]
    R --> N[Adresse inexistante]
    O --> EO[event Open]
    C --> EC[event Click]
    U --> ESU[Suppression - List-Unsubscribe]
    S --> ECO[Complaint SNS]
    N --> EB[Bounce dur SNS]
    EO --> ANA[Analytics tenant]
    EC --> ANA
    ESU --> SUP[Suppression AUTO + alerte réputation]
    ECO --> SUP
    EB --> SUP
```

---

## 5. Utilisateur final — Marketeur (campagne)

```mermaid
flowchart TD
    A[Importe contacts] --> B[Segmente - listes, custom fields]
    B --> C[Crée une campagne<br/>template, A/B, tracking]
    C --> D[GreeZe filtre les suppressions<br/>bounces, désabonnés]
    D --> E[Envoi throttlé<br/>warmup / IP pool du tenant]
    E --> F[Analytics temps réel<br/>open / click / bounce / unsub]
```

---

## 6. Utilisateur final — Agent support (inbound)

```mermaid
flowchart TD
    A[Email entrant sur le domaine] --> B[SES inbound]
    B --> C[Parsing MIME]
    C --> D[Routage - form rules]
    D --> E[Unified Inbox]
    E --> F[Répond via inbox]
    E --> G[Live chat widget]
    E --> H[Formulaires]
```

---

## 7. Utilisateur final — Admin (équipe & facturation)

```mermaid
flowchart TD
    A[Invite des membres - rôles] --> B[Suit l'usage - metering]
    B --> C[Choisit un plan]
    C --> D[Checkout Stripe]
    D --> E[Abonnement actif]
    E --> F[Quota appliqué - CheckQuota]
    F -->|dépassement| G[Envoi bloqué]
    F -->|OK| H[Envoi autorisé]
    E --> I[Factures + dashboard réputation]
```

---

## 8. Admin / Ops — Délivrabilité

```mermaid
flowchart TD
    A[Events SNS agrégés] --> B[Bounce rate / complaint rate<br/>par domaine & tenant]
    B --> C{Seuils AWS approchés ?}
    C -->|oui| D[⚠️ Alerte avant suspension SES]
    C -->|non| E[OK]
    A --> F[Warmup progressif par IP pool]
    G[Rapports DMARC - RUA] --> H[Parsing XML] --> I[Dashboard : qui usurpe le domaine ?]
```
