# GreeZe-Email — Analyse concurrentielle & grille tarifaire

> Recherche menée en décembre 2026. Prix en USD (tarifs publics constructeurs).
> Les modèles diffèrent (volume d'emails vs nombre de contacts vs produits séparés) —
> colonnes normalisées au mieux pour comparaison.

---

## 1. Tableau comparatif des prix (10+ concurrents)

| # | Concurrent | Modèle | Free tier | Entrée payante | ~50 000 emails/mois | ~100 000 emails/mois | Dépassement |
|---|---|---|---|---|---|---|---|
| 1 | **Brevo** | Volume d'emails | 300 emails/j, contacts illimités (100k) | $9/mo (Starter) | ~$18–65 (Business) | sur devis selon volume | inclus au palier |
| 2 | **Mailgun** | Volume d'emails | 100 emails/j | $15/mo (10k) | $35/mo (Foundation) | $75–90/mo (Scale) | $1,10–1,80 /1k |
| 3 | **Mailtrap** | 3 produits séparés | 1k/mo (API), 50 (sandbox) | $15/mo (API 10k) | ~$50+ | ~$90+ | selon produit |
| 4 | **SendGrid** (Twilio) | Volume d'emails | 60 j d'essai, 100/j | $19,95/mo (50k) | $19,95/mo | $34,95 (Ess.) / $89,95 (Pro) | par palier |
| 5 | **Postmark** | Volume d'emails | 100 emails/mo | $15/mo (10k) | $55/mo | ~$100/mo | $1,20–1,80 /1k |
| 6 | **Resend** | Volume d'emails | 3 000/mo (100/j) | $20/mo (50k) | $20/mo (Pro) | $35/mo (Pro) | $0,46–0,90 /1k |
| 7 | **Amazon SES** | Pay-as-you-go | 3k/mo (12 mois) | aucun minimum | **$5–8/mo** | **$10–16/mo** | $0,10–0,16 /1k |
| 8 | **Mailjet** (Sinch) | Volume d'emails | 6 000/mo (200/j) | $9/mo (8k) | $40 (Essential) | ~$59+ (Premium) | $1,20–2,58 /1k |
| 9 | **Mailchimp Transac.** (Mandrill) | Blocs de 25k | ❌ (plan payant requis) | $20/bloc + plan | ~$60/mo | ~$80/mo | dégressif par bloc |
| 10 | **SparkPost** (Bird) | Volume d'emails | 1 000/mo (50/j) | $15–20/mo (50k) | $15–20/mo | $80/mo (Growth) | $0,55–0,85 /1k |
| 11 | **Loops.so** | Par contacts | 1 000 contacts | $49/mo (5k contacts) | emails illimités | emails illimités | — (par contacts) |

**Lecture clé :**
- **Le moins cher au volume** = Amazon SES (brique brute, pas de produit). C'est **notre coût de revient** → marge énorme possible.
- **Transactionnel pur le moins cher packagé** = Resend ($20/100k), SparkPost.
- **Les plus chers** = Postmark, Mailchimp Transactional, SendGrid Pro.
- **Mailtrap** facture **3 abonnements séparés** (API / sandbox / marketing) → douloureux : *notre opportunité = tout-en-un*.

---

## 2. Fonctionnalités qu'ils ont et que nous n'avons pas (encore)

État GreeZe-Email = Posta + chantiers prévus (SES, Sandbox, Billing, Délivrabilité).

| Fonctionnalité | Qui l'a | Nous ? | Verdict |
|---|---|---|---|
| Envoi transactionnel API + SMTP | tous | ✅ | parité |
| Campagnes marketing + listes + segments | Brevo, Mailjet, Mailchimp | ✅ | parité |
| Inbound / parsing | Mailgun, SendGrid, Postmark | ✅ | parité (+ live chat & forms : avantage) |
| Sandbox de test (capture) | **Mailtrap** | ⏳ chantier B | à livrer |
| Dedicated IP + warmup | Mailgun, SendGrid, SparkPost | ⏳ chantier D | à livrer |
| Validation / vérification d'emails | Mailgun, Brevo | ✅ (`verifier`) | parité |
| **Automation / journey builder visuel** | Brevo, Mailchimp | ❌ | **manque** |
| **CRM / pipeline de deals** | Brevo | ❌ | manque (hors cœur email) |
| **Landing pages / signup forms** | Brevo, Mailchimp | 🟡 (`form` builder partiel) | à renforcer |
| **Éditeur drag-and-drop d'emails** | Brevo, Mailchimp, Mailjet | 🟡 (templates, éditeur à confirmer) | à renforcer |
| **Assistant IA (contenu/sujets)** | Brevo, SendGrid, Mailchimp | ❌ | **manque** |
| **Serveur MCP (intégration agents IA)** | Mailtrap, Loops | ❌ | manque (mais `mcp-service` existe côté GreeZe WhatsApp → réutilisable) |
| Inbox placement / seed testing | Mailtrap, (délivr. avancée) | ⏳ chantier D4 (optionnel) | à livrer |
| **Multicanal SMS / WhatsApp** | Brevo, Mailjet (Sinch) | 🟢 | **avantage GreeZe** (WhatsApp déjà en ligne) |

### Les 3 vrais manques à considérer
1. **Automation / journey builder visuel** — standard chez Brevo/Mailchimp pour le marketing. Gros chantier UX.
2. **Assistant IA** — devenu attendu en 2026 (génération sujets/contenu, optimisation).
3. **Serveur MCP** — Mailtrap et Loops l'ont ; tendance 2026 forte. *Atout : GreeZe a déjà un `mcp-service` (côté WhatsApp) à porter.*

### Nos avantages différenciants
- **Tout-en-un** (sending + sandbox + marketing + inbound) vs Mailtrap qui facture 3 produits.
- **Coût de revient SES** → prix agressifs possibles.
- **Multicanal natif** : email + **WhatsApp** (écosystème GreeZe) — aucun concurrent email pur ne l'a nativement.
- **Self-hostable / souveraineté** (base Posta AGPL).

---

## 3. Grille tarifaire GreeZe-Email proposée (v2 — avec garde-fous)

Stratégie : **sous-coter le marché packagé** grâce au coût SES, **tout-en-un** (pas de produits
séparés façon Mailtrap), et monter en gamme sur l'IP dédiée + multicanal.

> ### ⚠️ Garde-fous verrouillés
> 1. **Coût de revient = SES à la carte $0,10/1k** (PAS Essentials $0,16/1k). Basculer le
>    compte AWS explicitement sur le tarif à la carte, sinon les plans haut volume sont
>    déficitaires.
> 2. **Marge brute cible minimale = 40%** sur l'envoi, à chaque palier.
> 3. **Overage** facturé au-delà du quota (comme tous les concurrents) → pas de volumes
>    plats illimités qui plombent la marge.

| Plan | Prix /mois | Emails/mois inclus | Overage | Contacts | Sandbox | Dedicated IP | Support | Cible |
|---|---|---|---|---|---|---|---|---|
| **Free** | $0 | 3 000 (100/j) | bloqué | 1 000 | ✅ | ❌ | communauté | test / hobby |
| **Starter** | **$9** | 25 000 | $0,40 /1k | 5 000 | ✅ | ❌ | email | devs / startups |
| **Growth** | **$29** | 100 000 | $0,35 /1k | 25 000 | ✅ | option +$29 | prioritaire | PME, SaaS |
| **Pro** | **$99** | 500 000 | $0,30 /1k | illimités | ✅ | 1 incluse | chat + email | scale-up |
| **Business** | **$349** | 2 000 000 | $0,25 /1k | illimités | ✅ | 2 incluses + warmup | prioritaire | gros volumes |
| **Enterprise** | sur devis | illimité | négocié | illimités | ✅ | pools dédiés + SLA | dédié | multicanal, souveraineté |

### Justification marges (coût SES à la carte $0,10/1k — garde-fou #1)
| Plan | Prix | Coût SES envoi | Marge brute envoi | ≥ 40% ? |
|---|---|---|---|---|
| Starter 25k | $9 | $2,50 | ~72% | ✅ |
| Growth 100k | $29 | $10 | ~66% | ✅ |
| Pro 500k | **$99** | $50 | ~49% | ✅ |
| Business 2M | **$349** | $200 | ~43% | ✅ |

> Ajustements v2 : Pro $89 → **$99** et Business $249 → **$349** pour tenir la marge ≥40%
> une fois VPS, stockage et support inclus. Les add-ons IP dédiée (coût AWS) sont refacturés
> en sus. La vraie marge produit vient du tout-en-un (sandbox + marketing) et du multicanal.

### Positionnement vs concurrence (toujours le moins cher, v2)
| Volume | GreeZe v2 | Resend | SendGrid | Mailgun | Postmark |
|---|---|---|---|---|---|
| 25k | **$9** | $20 | ~$20 | $35 | ~$42 |
| 100k | **$29** | $35 | $35–90 | $75–90 | ~$100 |
| 500k | **$99** | $350 | ~$400 | ~$500 | ~$245 |
| 2M | **$349** | ~$1 000 | ~$1 000 | ~$1 250 | ~$900 |

- **vs Mailtrap** : un seul plan couvre sending **+ sandbox** (eux : 2 abonnements).
- **vs Brevo/Mailjet** : prix d'entrée aligné ($9) mais volume supérieur + WhatsApp inclus via GreeZe.
- Même après le réajustement v2, GreeZe reste **le moins cher à tous les paliers** (hors SES brut, qui est le coût de revient).
- **Point faible connu** : Loops (modèle au contact, emails illimités) peut battre GreeZe sur le cas « très haute fréquence / petite liste ».

---

## 4. Recommandations

1. **Lancer** avec Free → Business, modèle **au volume d'emails** (comme Mailgun/Resend/SendGrid), plus lisible que le modèle contacts.
2. **Verrouiller le tarif SES à la carte** ($0,10/1k) au niveau du compte AWS — sinon marge négative en haut volume.
3. **Positionner le tout-en-un** (sending + sandbox) comme argument #1 contre Mailtrap.
4. **Combler en priorité** : éditeur drag-and-drop + serveur MCP (réutiliser `mcp-service`) + assistant IA — ce sont les attentes 2026.
5. **Jouer le multicanal WhatsApp** comme différenciateur unique dès le marketing.
6. **Prévoir une offre au contact** (façon Loops) pour ne pas perdre le segment « haute fréquence / petite liste ».

---

## Sources

- Brevo : [smtpedia](https://smtpedia.com/platforms/brevo/pricing/), [enrichlabs](https://www.enrichlabs.ai/blog/brevo-pricing)
- Mailgun : [activepieces](https://www.activepieces.com/blog/mailgun-pricing-2026-free-plan-tiers-and-costs), [blueyemail](https://blueyemail.com/compare/mailgun/pricing)
- Mailtrap : [usebouncer](https://www.usebouncer.com/mailtrap-pricing/), [emailsoftwareinsights](https://www.emailsoftwareinsights.com/reviews/mailtrap/pricing/)
- SendGrid : [twilio](https://www.twilio.com/en-us/products/email-api/pricing), [superdupr](https://superdupr.com/blog/sendgrid-pricing)
- Postmark : [activepieces](https://www.activepieces.com/blog/postmark-pricing-plans-costs-by-volume-2026-guide), [smtpedia](https://smtpedia.com/platforms/postmark/pricing/)
- Resend : [coss](https://coss.com/blog/resend-pricing), [blueyemail](https://blueyemail.com/compare/resend/pricing)
- Amazon SES : [superdupr](https://superdupr.com/blog/amazon-ses-pricing), [smtpedia](https://smtpedia.com/platforms/amazon-ses/pricing/)
- Mailjet : [activepieces](https://www.activepieces.com/blog/mailjet-pricing-2026-plans-costs-and-add-ons), [smtpedia](https://smtpedia.com/platforms/mailjet/pricing/)
- Mailchimp Transactional : [mailchimp](https://mailchimp.com/pricing/transactional-email/), [emailbase](https://emailbase.net/blog/mailchimp-transactional-pricing)
- SparkPost : [softwaresuggest](https://www.softwaresuggest.com/sparkpost/pricing), [contentmation](https://contentmation.com/marketing-tools/sparkpost)
- Loops.so : [bestnewsletterplatforms](https://www.bestnewsletterplatforms.com/item/loops/), [pricingsaas](https://pricingsaas.com/companies/loops)
