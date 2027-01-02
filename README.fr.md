<h1 align="center">eeRouter</h1>

<p align="center">
  <strong>Easy Enterprise AI Router</strong><br />
  Passerelle d'IA et console d'administration auto-hébergées et open source pour les API compatibles OpenAI et Anthropic.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="MIT License" /></a>
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" alt="Go 1.22+" />
  <img src="https://img.shields.io/badge/Vue-3-42b883?logo=vue.js&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/MySQL-8-4479A1?logo=mysql&logoColor=white" alt="MySQL 8" />
  <img src="https://img.shields.io/badge/Redis-4+-DC382D?logo=redis&logoColor=white" alt="Redis 4+" />
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <strong>Français</strong> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.ar.md">العربية</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">
  <a href="#quest-ce-queerouter">Qu'est-ce qu'eeRouter</a> ·
  <a href="#fonctionnalités-clés">Fonctionnalités</a> ·
  <a href="#cas-dutilisation">Cas d'utilisation</a> ·
  <a href="#démarrage-rapide">Démarrage rapide</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#référence-api">Référence API</a> ·
  <a href="#contribution">Contribution</a>
</p>

---

## Qu'est-ce qu'eeRouter

**eeRouter** est une passerelle de routage d'IA et une console d'administration auto-hébergées, inspirées d'OpenRouter et de LiteLLM, mais conçues de zéro avec un **backend Go 1.22** et un **frontend Vue 3 (TypeScript)**.

Il dissocie les **comptes virtuels + modèles virtuels** des **comptes réels + modèles réels** :

- Les clients ne détiennent qu'une **clé API virtuelle** émise par eeRouter (`ee-...`), une seule **BaseURL** et un **ID de modèle virtuel**.
- eeRouter achemine chaque requête vers un modèle réel selon votre stratégie de routage ou vos règles personnalisées, bascule automatiquement en cas de défaillance d'un amont et enregistre l'utilisation, le contenu des requêtes et les réponses.
- Les clés API réelles des fournisseurs en amont ne quittent jamais le serveur et ne sont jamais renvoyées par l'API de gestion.

```
Client  →  {BaseURL}/v1/chat/completions  |  {BaseURL}/v1/messages
              │
              ▼
        Passerelle eeRouter
        ├── recherche de compte virtuel / modèle virtuel
        ├── moteur de règles + stratégie de routage (priorité / pondéré / tourniquet / latence minimale)
        ├── basculement + refroidissement
        ├── en-têtes de traduction de protocole, extraction de l'utilisation, transmission directe SSE
        └── enregistrements d'utilisation + capture requête/réponse (standard : Redis → MySQL ; lite : SQLite local, aucun enregistrement de cache)
              │
              ▼
        Comptes réels (BaseURL OpenAI / BaseURL Anthropic)
```

**Stack technique**

| Couche | Technologie |
| --- | --- |
| Backend | Go 1.22, bibliothèque standard `net/http` (sans framework web) ; prend en charge le mode standard (MySQL + Redis) et le mode lite (SQLite, sans Redis) |
| Frontend | Vue 3, TypeScript, Vite (système de conception sur mesure, sans bibliothèque d'interface lourde) |
| Stockage | standard : MySQL 8 pour les données métier, l'utilisation et le cache persisté ; Redis 4+ pour les sessions, l'état d'exécution du routage et la file de cache en attente. lite : un fichier SQLite local pour les données métier et l'utilisation (les sessions et l'état d'exécution du routage résident dans la mémoire du processus) ; aucun enregistrement de cache |
| Déploiement | Binaire unique servant à la fois l'API et la SPA, ou Docker Compose |

---

## Pourquoi eeRouter

Gérer les appels aux LLM entre fournisseurs et équipes devient vite compliqué : formats d'API différents, clés éparpillées entre les services, absence de basculement et aucune visibilité sur ce qui a été envoyé ou dépensé.

eeRouter résout ces problèmes avec un seul service léger et auto-hébergé :

- **Une passerelle, deux protocoles** — acceptez à la fois OpenAI Chat Completions et Anthropic Messages de la part des clients, et transmettez chaque requête dans son format natif au bon fournisseur en amont.
- **Virtualiser l'accès** — émettez des comptes et des clés virtuels indépendants par équipe ou application sans partager les clés réelles des fournisseurs en amont.
- **Routage intelligent** — acheminez selon la priorité, le poids, le tourniquet, la latence ou des expressions de règles personnalisées sûres.
- **Basculement automatique** — lorsqu'un amont renvoie une erreur ou est limité en débit, passez au candidat suivant et mettez l'association défaillante en refroidissement.
- **Observabilité complète** — enregistrements d'utilisation par requête, tableaux de bord et statistiques d'utilisation à quatre dimensions ; le mode standard prend également en charge une capture facultative des requêtes/réponses pour l'audit et le débogage.
- **Console et API multilingues** — English (par défaut), 中文, Français, Русский, Español, العربية, 日本語 et 한국어. La langue de l'interface est modifiable sur la page de connexion et dans la console ; les messages de l'API backend suivent la même préférence `Accept-Language`, avec l'anglais par défaut et comme repli.
- **Empreinte réduite** — backend en bibliothèque standard Go, un seul binaire statique et MySQL + Redis que vous exécutez probablement déjà ; ou choisissez le mode lite avec un simple fichier SQLite local et aucun service externe.

---

## Fonctionnalités clés

### Entités

| Entité | Description | Champs clés |
| --- | --- | --- |
| Compte virtuel | Point d'entrée destiné aux clients, détenu par une équipe ou une application | Nom, clé API (`ee-` + 32 caractères alphanumériques), description, actif |
| Modèle virtuel | Appartient à un compte virtuel ; c'est la valeur `model` envoyée par les clients | ID de modèle, fenêtre de contexte (1 000 000 par défaut), tokens de sortie max (128 000 par défaut), mode/stratégie/règles de routage |
| Compte réel | Identifiants du fournisseur en amont | Nom, clé API, BaseURL OpenAI + commutateur de format, BaseURL Anthropic + commutateur de format |
| Modèle réel | Modèle en amont appelable sous un compte réel | ID de modèle en amont, fenêtre de contexte, tokens de sortie max |
| Association | Modèle virtuel ↔ modèle réel (plusieurs-à-plusieurs) | Priorité (la plus faible est essayée en premier), poids, actif |

**Formats d'interface et BaseURL**

| Protocole client | BaseURL virtuelle unifiée | Chemin ajouté | Champ du compte réel utilisé en amont |
| --- | --- | --- | --- |
| OpenAI Chat Completions | `{public_base_url}/v1` | `/chat/completions` | `openai_base_url` + `/chat/completions` |
| Anthropic Messages | `{public_base_url}` | `/v1/messages` | `anthropic_base_url` + `/v1/messages` (ou `/messages` lorsque la BaseURL se termine déjà par `/v1`) |

### Passerelle et routage

- **Compatibilité des protocoles**
  - `POST /v1/chat/completions` → transmis vers la BaseURL OpenAI du compte réel + `/chat/completions`
  - `POST /v1/messages` → transmis vers la BaseURL Anthropic du compte réel + `/v1/messages` (ou `/messages` lorsque la BaseURL se termine déjà par `/v1`)
  - `GET /v1/models` → liste les modèles virtuels actifs du compte virtuel appelant
  - CORS activé pour les clients basés sur navigateur
- **Authentification** : `Authorization: Bearer ee-xxx` ou `x-api-key: ee-xxx` ; la clé virtuelle n'est jamais transmise en amont.
- **Réécriture des requêtes** : remplace `model` par l'ID du modèle réel, remplace l'en-tête d'authentification par la clé du compte réel, conserve les autres en-têtes (par ex. `anthropic-beta`) et paramètres.
- **Streaming** : SSE est transmis morceau par morceau et envoyé immédiatement. Pour le streaming OpenAI, `stream_options.include_usage=true` est ajouté automatiquement afin d'obtenir l'utilisation réelle des tokens.

### Stratégies de routage et règles personnalisées

Chaque modèle virtuel possède un `routing_mode` :

- `preset` — applique une stratégie à toutes les associations actives prenant en charge le protocole de la requête.
- `rules` — évalue les règles de haut en bas ; la **première règle correspondante** l'emporte. Les cibles de la règle sont essayées dans l'ordre de sélection. Lorsque `rule_fallback=true`, les autres associations disponibles sont ajoutées à la suite selon la stratégie par défaut ; lorsque `false`, seules les cibles de la règle sont essayées. Si aucune règle ne correspond, toutes les associations disponibles sont utilisées avec la stratégie par défaut.

Stratégies intégrées :

| Stratégie | Comportement |
| --- | --- |
| `priority` | Essaie les associations par priorité croissante (départage par ID d'association). Prévisible et le plus couramment utilisé. |
| `weighted` | Ordre aléatoire sans remise selon le poids ; un poids plus élevé signifie une plus grande probabilité d'être essayé en premier. |
| `round_robin` | Fait tourner le premier choix par modèle virtuel à l'aide d'un curseur stocké dans Redis. |
| `least_latency` | Privilégie l'association dont la latence moyenne récente est la plus faible ; les associations non mesurées sont sondées en premier. La latence est suivie par une EWMA dans Redis (`gateway.latency_ewma_alpha`) avec une TTL d'une heure. |

Expressions de règles personnalisées (analysées en toute sécurité, sans `eval`) :

- Variables : `tokens` (tokens d'entrée estimés), `max_output_tokens`, `stream`, `has_tools`, `has_images`, `message_count`, `protocol` (`openai` / `anthropic`), `user`, `model`
- Fonctions : `header("x-name")`, `contains(a, b)`, `startsWith(a, b)`, `lower(a)`, `len(a)`
- Opérateurs : `and` / `or` / `not` (aussi `&&` / `||` / `!`), `==` `!=` `>` `>=` `<` `<=`, `contains` / `startsWith` en position infixe
- Exemples : `tokens > 128000`, `tokens > 100000 and has_tools`, `protocol == "anthropic"`, `header("x-route") == "fast"`, `user contains "vip"`

Les règles sont validées par le backend à l'enregistrement (syntaxe, variables/fonctions, appartenance des cibles). La page du modèle virtuel inclut un **aperçu de la route** qui simule un contexte de requête (protocole, tokens, streaming, outils, images, en-têtes, etc.) et affiche la règle correspondante et l'ordre des candidats sans effectuer d'appel réel ni faire avancer le curseur du tourniquet.

### Basculement et refroidissement

- Les candidats sont essayés dans l'ordre. En cas d'erreur réseau/de connexion, d'erreur de lecture de réponse ou de réponse en amont `401` `403` `404` `408` `409` `425` `429` et `5xx`, eeRouter essaie le candidat suivant et met en refroidissement l'association défaillante (`gateway.cooldown_seconds`, 30 secondes par défaut, stocké dans Redis avec un préfixe de clé).
- Les associations en refroidissement sont ignorées en premier ; si tous les candidats sont en refroidissement, ils sont tout de même tous essayés dans l'ordre.
- Les erreurs de requête telles que `400` `413` `415` `422` sont renvoyées telles quelles depuis l'amont et ne déclenchent pas de basculement.
- Les requêtes non-streaming peuvent basculer entièrement avant l'écriture de la réponse. Les requêtes en streaming cessent de basculer dès que l'amont renvoie un 2xx et que les en-têtes de réponse sont écrits.
- Si tous les candidats échouent, la dernière réponse d'erreur de l'amont est renvoyée ; s'ils ont tous échoué pour des erreurs réseau, un 502 adapté au protocole est renvoyé.

### Capture des requêtes / réponses (cache d'audit — mode standard uniquement)

Ce « cache » est une **archive des corps de requête et de réponse** destinée à l'audit, à l'inspection de rejeu et au dépannage — il n'est pas utilisé pour répondre aux appels de modèle.

> Le mode lite ne fournit pas d'enregistrements de cache : la console masque l'entrée Enregistrements de cache et `/api/cache/*` renvoie 404.

```
filtres de correspondance → écriture dans la file Redis (SET EX + index ZSET) → vidage par lots périodique/manuel vers MySQL → nettoyage automatique au-delà de la rétention
```

- Clés Redis (préfixées par `redis.key_prefix`) : `cache:item:{id}`, `cache:index`.
- Une tâche en arrière-plan vide la file vers MySQL toutes les `flush_interval_seconds` (30 s par défaut) par lots de `batch_size`. Les écritures utilisent `INSERT IGNORE` et ne sont acquittées qu'après succès, de sorte qu'un plantage n'entraîne ni perte ni duplication d'enregistrements. Un vidage est également tenté lors d'un arrêt gracieux.
- La page **Enregistrements de cache** fusionne les enregistrements Redis en attente avec les enregistrements MySQL persistés (les en attente d'abord) et propose une action manuelle « Vider maintenant ».
- Paramètres de capture (modifiables dans la console, stockés dans la table MySQL `settings`) :
  - interrupteur principal, capturer le corps de la requête, capturer le corps de la réponse, requêtes réussies uniquement
  - filtres : comptes virtuels, modèles virtuels, mot-clé de contenu (correspondance de sous-chaîne insensible à la casse sur la requête/la réponse), tokens totaux min/max
  - `ttl_seconds` (60 s à 30 jours, 86400 par défaut), `retention_days` (0 = pour toujours, 30 par défaut)
  - `flush_interval_seconds`, `batch_size`, `max_body_bytes` (256 Ko par défaut ; les corps plus grands sont tronqués et marqués), `queue_max_items`
- Les échecs de capture sont journalisés comme avertissements et n'affectent jamais le proxy ni la comptabilisation de l'utilisation.

### Statistiques d'utilisation

- Chaque appel valide atteignant un modèle virtuel (succès ou échec final) écrit une ligne dans `usage_records` : ID de requête, compte/modèle virtuel, compte/modèle réel, protocole, succès, code de statut, tokens d'entrée/sortie/total, latence, temps jusqu'au premier token, tentatives et message d'erreur.
- Comptabilisation des tokens :
  - OpenAI non-streaming : `usage.prompt_tokens / completion_tokens` ; streaming : le dernier morceau contenant `usage` (avec `include_usage` activé automatiquement).
  - Anthropic non-streaming : `usage.input_tokens / output_tokens`, en incluant `cache_creation_input_tokens` et `cache_read_input_tokens` dans les tokens d'entrée ; streaming : agrégés à partir de `message_start` et `message_delta`.
  - Si l'amont omet l'utilisation, la passerelle l'estime (ASCII ≈ 4 caractères/token, non-ASCII ≈ 1,33 caractères/token, images ≈ 1000 tokens d'entrée).
- Page **Vue d'ensemble** : KPI avec comparaison entre périodes, tendance quotidienne des tokens (graphique/tableau avec navigation au clavier et infobulles), répartition par protocole, Top 5 des modèles virtuels / modèles réels / comptes réels, requêtes récentes et guide de démarrage en 3 étapes lorsqu'il n'y a encore aucun trafic.
- Page **Statistiques d'utilisation** : quatre dimensions (compte virtuel, modèle virtuel, compte réel, modèle réel), plages de dates arbitraires et recherche par mot-clé, ligne des totaux et barres de répartition des tokens. Elle permet aussi de nettoyer les enregistrements d'utilisation antérieurs à une date choisie pour tous les enregistrements ou pour une entité d'une dimension — prévisualisez d'abord le nombre de lignes correspondantes, puis confirmez la suppression définitive ; les comptes et la configuration des modèles ne sont pas affectés.
- L'agrégation quotidienne utilise `server.stats_utc_offset_hours` (+8 par défaut).

### Console d'administration

| Page | Fonctionnalités |
| --- | --- |
| Connexion | Connexion administrateur avec cookie de session HttpOnly (stocké dans Redis en mode standard, dans la mémoire du processus en mode lite) ; sélecteur de langue de l'interface |
| Vue d'ensemble | KPI, tendance des tokens, répartition par protocole, Top 5, requêtes récentes, étapes de démarrage |
| Comptes virtuels | Affichage/copie de la BaseURL partagée, recherche, création/modification, génération/rotation de la clé API, révélation/copie de la clé, activation/désactivation, suppression |
| Modèles virtuels | Recherche/filtrage par compte, création/modification/activation/désactivation/suppression, ouverture de la configuration du routage |
| Détail du modèle virtuel | Mode de routage (stratégie fixe / règles personnalisées), quatre stratégies, éditeur de règles avec préréglages, sélecteur de cibles ordonné, interrupteur de repli, modification en ligne de la priorité/du poids/de l'état actif des associations, aperçu de la route avec motifs d'exclusion, garde-fou pour modifications non enregistrées |
| Comptes réels | Création/modification/activation/désactivation/suppression ; configuration des formats OpenAI et Anthropic, des BaseURL et aperçu de l'URL finale |
| Modèles réels | Recherche/filtrage par compte, création/modification/activation/désactivation/suppression ; préréglages de contexte et de sortie maximale |
| Enregistrements de cache | État de la capture et résumé de la file, filtres (recherche, protocole, résultat, source, date), liste paginée, tiroir de détail avec JSON formaté / SSE brut, vidage manuel, tiroir des paramètres de capture (mode standard uniquement) |
| Statistiques d'utilisation | Quatre dimensions, plages de dates rapides/personnalisées, recherche par mot-clé, ligne de synthèse et répartition des tokens |
| Informations système | BaseURL unifiées, état d'exécution (MySQL/Redis en mode standard, SQLite en mode lite), emplacement de la configuration, règles de transfert, exemples curl OpenAI/Anthropic |

L'interface est adaptative (responsive) : la barre latérale se replie en un tiroir sur les écrans étroits, les tableaux défilent horizontalement ; elle prend en charge les styles de focus clavier et `prefers-reduced-motion`, et conserve la disposition de la console de gauche à droite pour toutes les langues tout en affichant le texte arabe avec un ordre bidirectionnel (bidi) de droite à gauche correct.

**Langues d'interface prises en charge** : English (par défaut), 简体中文, Français, Русский, Español, العربية, 日本語, 한국어. Changez de langue depuis le sélecteur de la page de connexion, ou depuis la barre latérale ou l'en-tête mobile de la console. Le choix est enregistré dans le navigateur. La console envoie également la langue sélectionnée dans l'en-tête `Accept-Language`, afin que la validation backend et les messages d'erreur de l'API soient eux aussi localisés (les messages non traduits retombent en anglais).

### Posture de sécurité

- Les clés API des comptes réels sont stockées côté serveur et ne sont jamais renvoyées par l'API de gestion ni affichées dans la console.
- Les cookies de session administrateur sont `HttpOnly`, `SameSite=Lax` et `Secure` lorsqu'ils sont servis via HTTPS / des en-têtes de proxy de confiance.
- Les expressions de règles personnalisées sont analysées par un analyseur dédié ; aucune évaluation dynamique de code.
- Les clés API virtuelles sont générées avec un aléa cryptographique (`ee-` + 32 caractères alphanumériques) et peuvent être renouvelées à tout moment (les anciennes clés deviennent immédiatement invalides).

---

## Cas d'utilisation

- **Routage multi-fournisseurs** — exposez un point de terminaison compatible OpenAI et/ou Anthropic aux applications tout en routant vers différents amonts selon le modèle ou la règle de requête.
- **Isolation des équipes / locataires** — attribuez à chaque équipe ou application son propre compte virtuel et sa propre clé API ; révoquez ou renouvelez les clés sans toucher aux identifiants réels du fournisseur.
- **Maîtrise des coûts et de la fiabilité** — privilégiez par défaut des modèles moins chers ou plus rapides, basculez vers des modèles premium en cas d'échec, routez les requêtes à contexte long ou avec appel d'outils vers des modèles spécialisés.
- **Haute disponibilité avec basculement** — configurez plusieurs comptes réels/associations avec des stratégies de priorité ou pondérées pour résister aux limites de débit et aux pannes en amont.
- **Audit et débogage** — capturez sélectivement les corps de requête/réponse (par exemple uniquement les requêtes échouées, certains comptes ou des correspondances de mots-clés) et inspectez-les dans la console.
- **Visibilité sur l'utilisation** — suivez les requêtes, tokens, taux de réussite et latences par équipe, modèle ou amont sans construire votre propre pipeline de facturation/journalisation.
- **Migration progressive** — passez d'un fournisseur ou modèle à un autre par règle ou priorité, tout en gardant le code de vos clients inchangé.

---

## Démarrage rapide

### Option 0 — Téléchargement et exécution (recommandé pour un essai rapide)

Aucun prérequis Go, Node.js, MySQL ou Redis : téléchargez le paquet de votre plateforme, extrayez-le et lancez le script de démarrage. Au premier démarrage, l'assistant de configuration s'ouvre (mode lite avec fichier SQLite local par défaut), puis le navigateur s'ouvre automatiquement.

**Installation en une commande (Linux / macOS) :**

```bash
curl -fsSL https://raw.githubusercontent.com/omnishelley/eerouter/main/scripts/install.sh | sh
cd ~/.local/share/eerouter && ./start.sh
```

**Téléchargement manuel** : récupérez `eerouter-<version>-<os>-<arch>.tar.gz` (Linux/macOS) ou `.zip` (Windows) depuis [GitHub Releases](https://github.com/omnishelley/eerouter/releases/latest) :

- **Linux / macOS** : extrayez puis exécutez `./start.sh` (si le fichier n'est pas exécutable, lancez d'abord `chmod +x start.sh eerouter`).
- **Windows** : extrayez puis double-cliquez sur `start.bat`.
- **macOS affiche « impossible de vérifier le développeur »** : exécutez `xattr -d com.apple.quarantine ./eerouter` puis réessayez (l'installation via le script ci-dessus n'est pas concernée).

> Le mode lite ne fournit pas d'enregistrement du cache requête/réponse et ne prend en charge qu'une seule instance ; utilisez Docker Compose ci-dessous (mode standard) ou l'image préconstruite `ghcr.io/omnishelley/eerouter:latest` en production. Les sommes de contrôle sont publiées dans `checksums.txt` de chaque Release.

### Option A — Docker Compose (recommandé)

Prérequis : Docker et Docker Compose v2.

```bash
git clone https://github.com/omnishelley/eerouter.git
cd eerouter
docker compose up -d --build
```

Cela démarre MySQL 8, Redis 7 et eeRouter sur <http://localhost:8011>.

Identifiants administrateur par défaut : `admin` / `eerouter123` (modifiez `EEROUTER_ADMIN_PASSWORD` dans `docker-compose.yml` pour tout déploiement non local).

### Option B — Exécution depuis les sources

Prérequis :

- Go 1.22+
- Node.js 20+ (avec npm)
- MySQL 8 et Redis 4+ (mode standard uniquement ; le mode lite ne nécessite qu'un fichier SQLite local et aucun service externe)

1. Préparez le fichier de configuration. Vous pouvez démarrer le serveur directement : si `config.yaml` est absent, un **assistant de configuration interactif en ligne de commande** s'exécute dans le terminal, demande le mode d'exécution (standard/lite, standard par défaut), l'adresse d'écoute, les identifiants administrateur et les paramètres de stockage correspondants (MySQL + Redis avec vérifications de connectivité, ou le chemin d'un fichier SQLite), écrit `config.yaml`, puis poursuit le démarrage. Sinon, copiez `config.example.yaml` vers `config.yaml` et modifiez-le, ou remplacez les valeurs avec les variables d'environnement `EEROUTER_*` (`config.yaml` contient des identifiants et est ignoré par Git). Exemple manuel :

```yaml
server:
  listen: ":8011"
  public_base_url: "auto"     # définissez une URL fixe en production, par ex. https://router.example.com
  dist_dir: "./web/dist"
admin:
  username: "admin"
  password: "eerouter123"     # à modifier
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "123456"
  database: "eerouter"
redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  key_prefix: "eerouter:"
```

La base de données `eerouter` et toutes les tables sont créées automatiquement au premier démarrage.

2. Installez les dépendances, compilez et exécutez :

```bash
make deps      # go mod download + npm install
make build     # compile web/dist et backend/bin/eerouter
make run       # démarre le serveur sur :8011
```

Ou étape par étape :

```bash
cd web && npm install && npm run build && cd ..
cd backend && go build -o bin/eerouter ./cmd/eerouter && cd ..
./backend/bin/eerouter -config config.yaml
# Ou exécuter en arrière-plan avec nohup : nohup ./backend/bin/eerouter -config config.yaml > eerouter.log 2>&1 & echo $! > eerouter.pid
```

Ouvrez <http://localhost:8011> et connectez-vous avec le compte administrateur défini dans `config.yaml`.

Mode développement avec rechargement à chaud du frontend :

```bash
# Terminal 1 — backend sur :8011
make dev-backend
# Terminal 2 — Vite sur :5173 (proxyfie /api et /v1 vers 127.0.0.1:8011)
make dev-web
```

---

### Option C — Mode lite simplifié (SQLite, sans Redis)

Pour les déploiements légers à instance unique sans MySQL ni Redis :

- Utilise un fichier SQLite local (mode WAL) créé automatiquement au premier démarrage ;
- La capture de cache des requêtes/réponses est indisponible (la console la masque et `/api/cache/*` renvoie 404) ;
- Les sessions d'administration et l'état d'exécution du routage (curseurs du tourniquet, EWMA de latence, refroidissements) résident dans la mémoire du processus et sont réinitialisés au redémarrage ; ils ne sont pas partagés entre les instances ;
- Le routage, le basculement, les statistiques d'utilisation et les fonctionnalités d'administration sont par ailleurs identiques au mode standard.

Définissez dans `config.yaml` (ou `EEROUTER_MODE=lite`, `EEROUTER_SQLITE_PATH=./eerouter.db`) :

```yaml
mode: "lite"
sqlite:
  path: "./eerouter.db"
admin:
  username: "admin"
  password: "eerouter123"     # à modifier
```

L'assistant de configuration interactif demande également le mode et ignore les invites MySQL/Redis lorsque `lite` est choisi.

## Premier routage en 3 minutes

Après vous être connecté :

1. **Comptes réels → Nouveau** — saisissez la clé API en amont, la BaseURL OpenAI (se terminant généralement par `/v1`) et/ou la BaseURL Anthropic (URL racine du service), puis activez le ou les formats de protocole correspondants.
2. **Modèles réels → Nouveau** — choisissez le compte réel et saisissez un ID de modèle en amont (par ex. `gpt-4.1`, `claude-sonnet-4-5`), avec la fenêtre de contexte et le nombre maximal de tokens de sortie (valeurs par défaut 1 000 000 / 128 000).
3. **Comptes virtuels → Nouveau** — eeRouter génère automatiquement une clé API `ee-`.
4. **Modèles virtuels → Nouveau** — choisissez le compte virtuel et saisissez l'ID de modèle que les clients utiliseront (par ex. `smart-chat`). Vous êtes automatiquement redirigé vers la page de configuration du routage.
5. Sur la page de routage, **Ajouter une association** (sélectionnez un ou plusieurs modèles réels), ajustez la priorité/le poids, choisissez une stratégie ou rédigez des règles personnalisées, puis validez l'ordre des candidats avec **Aperçu de la route**.
6. Appelez-le depuis un client :

```bash
# Format OpenAI — BaseURL = http://localhost:8011/v1
curl http://localhost:8011/v1/chat/completions \
  -H "Authorization: Bearer ee-your-virtual-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","messages":[{"role":"user","content":"Hello!"}]}'

# Format Anthropic — BaseURL = http://localhost:8011
curl http://localhost:8011/v1/messages \
  -H "x-api-key: ee-your-virtual-key" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","max_tokens":1024,"messages":[{"role":"user","content":"Hello!"}]}'
```

Avec les SDK :

```python
# SDK OpenAI
from openai import OpenAI

client = OpenAI(base_url="http://localhost:8011/v1", api_key="ee-your-virtual-key")
resp = client.chat.completions.create(
    model="smart-chat",
    messages=[{"role": "user", "content": "Hello!"}],
)
print(resp.choices[0].message.content)
```

```python
# SDK Anthropic
import anthropic

client = anthropic.Anthropic(base_url="http://localhost:8011", api_key="ee-your-virtual-key")
msg = client.messages.create(
    model="smart-chat",
    max_tokens=1024,
    messages=[{"role": "user", "content": "Hello!"}],
)
print(msg.content[0].text)
```

---

## Configuration

Toute la configuration se trouve dans `config.yaml` ; les variables d'environnement (`EEROUTER_*`) remplacent le fichier. Redémarrez le backend après avoir modifié les paramètres.

| Clé | Valeur par défaut | Description |
| --- | --- | --- |
| `mode` | `standard` | Mode d'exécution : `standard` utilise MySQL + Redis et prend en charge les enregistrements de cache ; `lite` utilise un fichier SQLite local sans Redis ni enregistrements de cache |
| `sqlite.path` | `./eerouter.db` | Chemin du fichier SQLite pour le mode lite (le répertoire parent est créé automatiquement) |
| `server.listen` | `:8011` | Adresse d'écoute de la console d'administration et de la passerelle |
| `server.public_base_url` | `auto` | BaseURL publique affichée/utilisée pour les comptes virtuels ; `auto` la déduit de l'hôte de la requête ; définissez une URL fixe en production |
| `server.dist_dir` | `./web/dist` | Répertoire de sortie de la compilation du frontend (relatif au répertoire de travail) |
| `server.stats_utc_offset_hours` | `8` | Décalage horaire utilisé pour l'agrégation quotidienne des statistiques |
| `server.trust_proxy_headers` | `false` | Faire confiance à `X-Forwarded-Proto` / `X-Forwarded-Host` provenant d'un reverse proxy |
| `admin.username` / `admin.password` | `admin` (mot de passe depuis la configuration ; Docker Compose définit `eerouter123`) | Connexion administrateur unique (à modifier en production) |
| `admin.session_ttl_hours` | `24` | Durée de vie de la session d'administration |
| `mysql.host/port/user/password/database` | port `3306`, base `eerouter` (hôte/utilisateur/mot de passe depuis la configuration) | Connexion MySQL ; la base de données est créée automatiquement (mode standard uniquement) |
| `mysql.max_open_conns/max_idle_conns/conn_max_lifetime_minutes` | `50` / `10` / `30` | Paramètres du pool de connexions (mode standard uniquement) |
| `redis.host/port/password/db` | port `6379`, DB `0` (hôte/mot de passe depuis la configuration) | Connexion Redis (mode standard uniquement) |
| `redis.key_prefix` | `eerouter:` | Préfixe de toutes les clés Redis (mode standard uniquement) |
| `gateway.response_header_timeout_seconds` | `120` | Délai d'attente des en-têtes de réponse en amont (y compris le premier octet du streaming) |
| `gateway.upstream_timeout_seconds` | `600` | Délai total pour les requêtes non-streaming |
| `gateway.cooldown_seconds` | `30` | Refroidissement d'une association après une erreur éligible au basculement |
| `gateway.max_request_body_bytes` | `20971520` | Taille maximale du corps de requête client (20 Mo) |
| `gateway.max_upstream_error_bytes` | `1048576` | Nombre maximal d'octets lus dans un corps d'erreur en amont |
| `gateway.latency_ewma_alpha` | `0.3` | Facteur de lissage EWMA pour `least_latency` |
| `gateway.default_anthropic_version` | `2023-06-01` | Valeur par défaut de `anthropic-version` envoyée en amont si le client l'omet |

Surcharges par variables d'environnement : `EEROUTER_MODE`, `EEROUTER_SQLITE_PATH`, `EEROUTER_LISTEN`, `EEROUTER_PUBLIC_BASE_URL`, `EEROUTER_ADMIN_USERNAME`, `EEROUTER_ADMIN_PASSWORD`, `EEROUTER_MYSQL_HOST/PORT/USER/PASSWORD/DATABASE`, `EEROUTER_REDIS_HOST/PORT/PASSWORD/DB/KEY_PREFIX`. Le chemin du fichier de configuration lui-même peut être défini avec `EEROUTER_CONFIG` (ou `-config`).

**Tables MySQL (mode standard)** : `virtual_accounts`, `virtual_models`, `virtual_model_targets`, `real_accounts`, `real_models`, `usage_records`, `cache_records`, `settings`.

**Tables SQLite (mode lite)** : le même ensemble moins `cache_records` ; créées automatiquement au premier démarrage.

**Clés Redis (mode standard, toutes préfixées)** : `session:{token}`, `rr:{virtual_model_id}`, `latency:{target_id}`, `cooldown:{target_id}`, `cache:item:{record_id}`, `cache:index`. En mode lite, les sessions et l'état d'exécution du routage (curseurs du tourniquet, EWMA de latence, refroidissements) résident dans la mémoire du processus.

**Notes de production** : modifiez le mot de passe administrateur par défaut, exécutez derrière HTTPS (reverse proxy), configurez une `server.public_base_url` fixe (ou activez `trust_proxy_headers`) et, en mode standard, utilisez un utilisateur MySQL dédié et une instance Redis protégée par mot de passe ; en mode lite, placez le fichier SQLite sur un stockage persistant, sauvegardez-le et exécutez une seule instance.

---

## Référence API

### Points de terminaison de la passerelle

| Méthode | Chemin | Remarques |
| --- | --- | --- |
| `POST` | `/v1/chat/completions` | OpenAI Chat Completions ; authentification via `Authorization: Bearer ee-...` (aussi `x-api-key`) |
| `POST` | `/v1/messages` | Anthropic Messages ; authentification via `x-api-key: ee-...` (aussi `Authorization: Bearer`) |
| `GET` | `/v1/models` | Liste les modèles virtuels actifs du compte virtuel appelant |

BaseURL affichées aux clients : OpenAI `{public_base_url}/v1`, Anthropic `{public_base_url}`.

### API de gestion

Tous les points de terminaison hormis `/api/auth/login` et `/api/health` exigent le cookie de session administrateur. Les erreurs utilisent `{"error":{"code":"...","message":"..."}}`.

| Méthode et chemin | Description |
| --- | --- |
| `POST /api/auth/login` / `POST /api/auth/logout` / `GET /api/auth/me` | Connexion, déconnexion, utilisateur actuel |
| `GET /api/health` / `GET /api/system/info` | Vérification d'état publique / informations système et sur les points de terminaison ; inclut `mode` (`standard`/`lite`) et l'état des dépendances correspondantes |
| `GET /api/virtual-accounts/generate-key` | Génère une clé `ee-` unique |
| `GET/POST /api/virtual-accounts`, `GET/PUT/DELETE /api/virtual-accounts/{id}`, `POST .../rotate-key` | Comptes virtuels |
| `GET/POST /api/real-accounts`, `GET/PUT/DELETE /api/real-accounts/{id}` | Comptes réels |
| `GET/POST /api/real-models`, `GET/PUT/DELETE /api/real-models/{id}` | Modèles réels |
| `GET/POST /api/virtual-models`, `GET/PUT/DELETE /api/virtual-models/{id}` | Modèles virtuels et configuration du routage (le détail `GET` renvoie `{model, targets}`) |
| `POST /api/virtual-models/{id}/targets` | Ajout d'associations par lot |
| `PUT/DELETE /api/targets/{id}` | Met à jour la priorité/le poids/l'état actif ou supprime une association |
| `POST /api/virtual-models/{id}/route-preview` | Aperçu de l'ordre des candidats, de la règle correspondante et des associations ignorées |
| `GET/PUT /api/cache/settings` | Lire/enregistrer les paramètres de capture (mode standard uniquement ; 404 en mode lite) |
| `GET /api/cache/records`, `GET /api/cache/records/{id}`, `POST /api/cache/flush` | Liste (fusion Redis + MySQL), détail, vidage manuel (mode standard uniquement ; 404 en mode lite) |
| `GET /api/stats/overview?days=7` | Indicateurs de la vue d'ensemble, tendance, répartition par protocole, Top 5, requêtes récentes |
| `GET /api/stats/usage?dimension=...&from=YYYY-MM-DD&to=YYYY-MM-DD&q=` | Statistiques d'utilisation à quatre dimensions et totaux |
| `GET /api/stats/usage/entities?dimension=...` | Liste les entités ayant des enregistrements d'utilisation pour cette dimension (sélecteur de cible de nettoyage) |
| `POST /api/stats/cleanup` | Supprime les enregistrements d'utilisation antérieurs à une date : `{before, dimension?, entity_id?, dry_run?}` ; `dry_run=true` compte uniquement les correspondances, un `dimension` vide signifie tous les enregistrements |

---

## Structure du projet

```
.
├── config.yaml                  # Configuration d'exécution
├── Dockerfile / docker-compose.yml
├── Makefile
├── backend/
│   ├── cmd/eerouter/main.go     # Point d'entrée : initialisation des dépendances, routes, arrêt gracieux, hébergement SPA
│   ├── internal/
│   │   ├── config/              # Configuration YAML + substitutions par variables d'environnement + validation
│   │   ├── database/            # Connexions MySQL / SQLite, création automatique de la base, schémas intégrés
│   │   ├── domain/              # Entités et validation partagée
│   │   ├── store/               # Tout l'accès aux données (différences de dialecte MySQL / SQLite isolées)
│   │   ├── routing/             # Analyseur d'expressions, moteur et stratégies de routage
│   │   ├── gateway/             # Proxy /v1 : extraction du contexte, basculement, transmission directe SSE, analyse de l'utilisation, exécution du routage Redis/mémoire
│   │   ├── capture/             # Paramètres de capture, filtres, file Redis, vidage périodique (mode standard uniquement)
│   │   ├── api/                 # API REST d'administration et authentification par session (stockage de sessions Redis/mémoire)
│   │   ├── i18n/                # Messages d'API localisés (en/zh/fr/ru/es/ar/ja/ko)
│   │   ├── idgen/               # Génération de clé API / d'ID de requête / d'UUID
│   │   └── integration/         # Tests de bout en bout avec de vrais MySQL/Redis et des simulations d'amont
│   └── go.mod
└── web/
    └── src/
        ├── api/                 # Définitions de types et assistants de requête
        ├── components/          # Modale, interrupteur, copie, pagination, graphique de tendance, aperçu de la route, sélecteur de langue
        ├── composables/         # État d'authentification, toast, boîte de confirmation
        ├── data/                # Préréglages d'API des fournisseurs
        ├── i18n/                # Cœur des locales et dictionnaires en/zh/fr/ru/es/ar/ja/ko
        ├── layouts/             # Coque de l'application avec barre latérale responsive
        ├── pages/               # Connexion, vue d'ensemble, comptes/modèles, routage, cache, utilisation, informations système
        ├── router/  styles/  utils/
        └── vite.config.ts
```

---

## Internationalisation (i18n)

La console web et l'API backend sont fournies en huit langues :

| Langue | Code de locale |
| --- | --- |
| English (par défaut) | `en` |
| 简体中文 | `zh` |
| Français | `fr` |
| Русский | `ru` |
| Español | `es` |
| العربية | `ar` |
| 日本語 | `ja` |
| 한국어 | `ko` |

- Changez de langue via le sélecteur en forme de globe sur la **page de connexion** ou dans la **barre latérale ou l'en-tête mobile** de la console.
- La langue sélectionnée est enregistrée dans `localStorage` (`eerouter.locale`) ; sans préférence enregistrée, l'interface utilise l'anglais par défaut.
- L'arabe conserve la même disposition de gauche à droite que l'anglais (barre latérale à gauche, contenu aligné à gauche, icône avant le libellé) ; le texte arabe lui-même s'affiche avec un ordre bidirectionnel (bidi) de droite à gauche correct.
- **Messages du backend** : les réponses de l'API sont localisées à partir de l'en-tête `Accept-Language` (ou d'un paramètre de requête `?lang=`) ; les valeurs prises en charge sont `en`, `zh`, `fr`, `ru`, `es`, `ar`, `ja`, `ko`. L'anglais est la langue par défaut et de repli pour les langues non prises en charge.
- Pour ajouter une langue d'interface : créez `web/src/i18n/locales/<code>.ts` avec les mêmes clés que `en.ts`, enregistrez-la dans `web/src/i18n/index.ts` et ajoutez-la à `localeOptions`. Pour les messages du backend, ajoutez `internal/i18n/messages_<code>.go` et enregistrez-le dans `internal/i18n/i18n.go`.

---

## Tests

```bash
# Tests backend (les tests d'intégration de bout en bout nécessitent MySQL/Redis définis dans config.yaml ; le mode lite ne nécessite aucun service externe)
cd backend && go test ./...

# Tests sans services externes (inclut les tests du stockage SQLite en mode lite)
cd backend && go test ./internal/config/ ./internal/routing/ ./internal/gateway/ ./internal/store/

# Vérification des types et compilation de production du frontend
cd web && npm run typecheck && npm run build
```

Les tests d'intégration dans `internal/integration` utilisent une base de données séparée (`eerouter_it`) et des préfixes de clés Redis éphémères, de sorte qu'ils ne touchent jamais aux données `eerouter`. Ils couvrent la connexion/l'authentification, le CRUD et la validation, les contrôles de non-fuite des associations et des clés, l'aperçu de la route et les règles personnalisées, le basculement OpenAI et l'ignorance des associations en refroidissement, la transmission directe SSE et l'analyse de l'utilisation, le non-streaming/streaming Anthropic, la transmission directe des 400 et les statistiques d'échec, les paramètres de filtre de cache/la liste fusionnée/le détail/le vidage, les statistiques d'utilisation à quatre dimensions, la rotation des clés, les suppressions en cascade et le nettoyage des règles, ainsi que la déconnexion.

---

## Limitations connues et remarques

- Implémente uniquement **OpenAI Chat Completions** et **Anthropic Messages** ; Embeddings, Responses, Images, Files et d'autres points de terminaison ne sont pas encore inclus.
- `tokens` dans les règles de routage est une estimation du nombre de tokens d'entrée basée sur les caractères, et non une tokenisation exacte ; les tokens de facturation/statistiques privilégient le champ `usage` en amont.
- Le « cache » est une archive de requêtes/réponses, et non un cache de réponses sémantique ou par prompt.
- Compte administrateur unique défini dans la configuration ; pas encore de RBAC multi-utilisateurs. Utilisez HTTPS en production.
- En mode standard, les curseurs de routage, l'EWMA de latence et l'état de refroidissement résident dans Redis et supposent une instance Redis unique ; `least_latency` sonde d'abord les associations non mesurées. En mode lite, ils résident dans la mémoire du processus, sont réinitialisés au redémarrage et ne sont pas partagés entre les instances.
- La capture des enregistrements de cache n'est disponible qu'en mode standard ; elle est indisponible en mode lite. Le filtrage par mot-clé du cache s'applique au contenu capturé ; le contenu dépassant `max_body_bytes` est tronqué avant le stockage et la correspondance.
- Le vidage en arrière-plan du cache est une tâche séquentielle par instance coordonnée via la file Redis ; l'arrêt gracieux ne vide que les éléments en attente de l'instance courante.
- Le mode lite utilise SQLite (WAL, un seul écrivain) et convient aux déploiements légers à instance unique ; les sessions d'administration sont conservées en mémoire et nécessitent une nouvelle connexion après un redémarrage.
- Le frontend est servi par le serveur Go depuis `server.dist_dir` ; derrière un reverse proxy, définissez `server.public_base_url` (ou `trust_proxy_headers`) afin que les BaseURL affichées soient accessibles aux clients.
- Les messages de l'API backend couvrent les huit langues prises en charge ; les messages sans traduction retombent en anglais.

---

## Contribution

Merci d'envisager de contribuer au programme eeRouter !

Veuillez :

1. Forkez le dépôt et créez une branche de fonctionnalité.
2. Gardez des modifications ciblées et suivez le style Go / Vue existant (pas de nouveau framework frontend, bibliothèque standard `net/http` côté backend).
3. Le système prend en charge huit langues (`en`, `zh`, `fr`, `ru`, `es`, `ar`, `ja`, `ko`) ; pour le texte de l'interface, ajoutez des clés dans **tous** les fichiers de locale — l'anglais est la source de vérité.
4. Exécutez `go test ./...`, `npm run typecheck` et `npm run build` avant d'ouvrir une PR.
5. Ouvrez d'abord une issue pour les fonctionnalités importantes afin que nous puissions nous aligner sur la conception.

---

## Licence

Le programme eeRouter est un logiciel open source distribué sous [licence MIT](LICENSE).
