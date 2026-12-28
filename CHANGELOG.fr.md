# Journal des modifications – I am THE SWARM

🇵🇱 [Polski](CHANGELOG.md) · 🇬🇧 [English](CHANGELOG.en.md) · 🇨🇳 [中文](CHANGELOG.zh.md) · 🇮🇳 [हिन्दी](CHANGELOG.hi.md) · 🇪🇸 [Español](CHANGELOG.es.md) · 🇺🇦 [Українська](CHANGELOG.uk.md)

Les modifications les plus récentes en haut. La première section est ajoutée automatiquement à la description de chaque version sur GitHub.

## 2026-12-28 – Confidentialité du code et des versions
- Suppression des identifiants de comptes personnels dans le code, l’interface et les métadonnées des installateurs. Le programme de mise à jour identifie le projet grâce à l’identifiant stable du dépôt et vérifie toujours la source et le SHA-256 des fichiers.
- Contrôle du code et des fichiers de distribution avant publication. Les notes historiques sont dans les [archives](docs/RELEASE-HISTORY.md).

## 2026-12-19 – Dossiers des modèles et importation d’outils
- Modèles et Appareils partagent le dossier par défaut. Le changer ne déplace aucun fichier et préserve les dossiers de recherche et de téléchargement.
- Amélioration des chemins Unicode et de la validation ZIP/JSON. Vérification des copies, affichage des conflits de noms et déplacement individuel des modèles Whisper GGML depuis l’ancien dossier.
- **Après un import ou un déplacement, vérifiez l’ancien dossier de chaque modèle.** L’import conserve l’original. Un conflit de noms peut empêcher le déplacement. Avant toute suppression, vérifiez que le modèle à destination est complet et fonctionne. **Amélioration prévue :** détecter et signaler automatiquement les fichiers restés dans l’ancien dossier.

## 2026-12-10 – Qualité, mises à jour, journal (revue senior)
- **Les tests verrouillent les publications :** la CI lance `go vet` et les tests (avec détecteur de concurrence) avant de compiler – un test en échec n’atteint plus les appareils. Ajout d’un scan de sécurité (govulncheck, staticcheck, gosec).
- **Mises à jour plus sûres :** signature ed25519 indépendante de GitHub (vérifiée avant l’installation ; activée avec une clé – voir docs/AKTUALIZACJE.md), déploiement par étapes avec « canari » (un mauvais build ne se propage pas à tout l’essaim) et retour à la version précédente quand une nouvelle boucle au redémarrage.
- **Journal précis :** le niveau « tout » journalise chaque requête (qui, résultat, taille, durée) et une trace complète après un plantage ; les secrets (clés, mots de passe) sont masqués. Le niveau se règle dans les réglages de l’appareil.
- **Version du format des données :** la configuration et l’état de l’essaim portent un numéro de format et des migrations – des versions différentes dans l’essaim ne se trompent pas sur les données de l’autre.
- **Nettoyage du code :** le modèle d’authentification est documenté et testé ; le script du panneau sorti de `index.html` vers son propre fichier (2745 → 190 lignes), sans changement de comportement. Notes : docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.

## 2026-12-10 – Sécurité, liste des téléchargements, progression des mises à jour, résistance aux pannes
- **Vulnérabilité critique corrigée :** un site web ouvert dans un navigateur sur un appareil de l’essaim pouvait envoyer des commandes au panneau (CSRF) et lancer n’importe quel programme, ou lire la clé de l’essaim (DNS rebinding). Les requêtes venant d’autres sites sont désormais bloquées, et les droits « de cet appareil » ne fonctionnent qu’à l’adresse 127.0.0.1/localhost.
- Les fichiers HTML/SVG ouverts en aperçu sont isolés : ils n’ont pas accès au panneau.
- Modifier les programmes des outils, les dossiers, les chemins du moteur et le site web exige le rôle d’administrateur (un opérateur ne peut plus lancer n’importe quel programme).
- En-têtes de sécurité du panneau, connexion renforcée, délais des serveurs, fichiers cachés du site web plus servis. Rapport (en polonais) : [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md).
- **Liste des téléchargements dans l’onglet Modèles :** ✕ à côté de chaque entrée terminée et « 🧹 Effacer les terminés » – retirer seulement l’entrée ou l’entrée avec le fichier téléchargé. Les entrées terminées se masquent d’elles-mêmes (réglage : après 1 h, 24 h, 7 jours ou jamais) ; celles en échec restent jusqu’à ce que vous les retiriez.
- **Progression de la mise à jour des appareils :** une barre pour toute la file, une barre par appareil et les étapes (téléchargement → tâches → installation → redémarrage).
- **50 pannes simulées** (moteur qui plante, réseau coupé, panne du coordinateur, fichiers endommagés, téléchargement interrompu…) – erreurs corrigées :
  - une réponse coupée par un plantage du moteur ou sans données valides n’est plus présentée comme terminée – la tâche reprend sur un autre appareil ;
  - un modèle inconnu ne bloque plus la requête – l’essaim utilise aussitôt le modèle « auto » (mode strict : erreur 404) ;
  - un fichier de réglages endommagé n’empêche plus le démarrage – l’application revient à la dernière bonne copie ;
  - la connexion via un appareil qui n’est pas le coordinateur déconnectait parfois aussitôt – la session fonctionne désormais tout de suite et la limite d’essais compte l’adresse réelle du client ;
  - un appareil retiré de l’essaim en cours de fonctionnement revient de lui-même au lieu de rester à l’écart ;
  - un même fichier n’est plus téléchargé plusieurs fois en même temps et la récupération d’un modèle n’attend plus indéfiniment ;
  - les réglages hors limites (p. ex. RAM 500 %, nombre de threads négatif) sont corrigés.
- Compilé avec Go 1.26 (correctifs de sécurité) ; **macOS 12 ou plus récent**.

## 2026-12-10 – Panneau : retour à la ligne des descriptions
- Les descriptions, badges et étiquettes d’état longs (p. ex. « pause : batterie… », « limites forcées · assoupli de… ») passent à la ligne au lieu de dépasser de la carte ; les boutons tiennent sur les écrans étroits.
- Le badge « ⚠ limites forcées » et la note sur l’assouplissement sont traduits dans toutes les langues du panneau, avec le bon pluriel pour le nombre d’étapes.

## 2026-12-10 – Réponses plus rapides
- **Compteur tok/s** : chaque réponse et les détails de la tâche indiquent combien de tokens par seconde le modèle a générés (et à quelle vitesse il a lu la requête).
- **Mémoire de contexte en 8 bits** (KV cache q8_0 avec flash attention) : moitié moins de RAM par conversation, longues conversations plus rapides et plus de contexte dans la même mémoire. Au choix dans les réglages de l’appareil : 8 bits (par défaut), 16 ou 4 bits.
- **La question suivante ne relit pas toute la conversation** – le moteur réutilise la partie déjà traitée (prompt cache).
- **Décodage spéculatif** : si l’appareil possède un petit modèle de la même famille (p. ex. Qwen2.5 0.5B à côté de Qwen2.5 7B), celui-ci propose quelques mots d’avance et le grand les vérifie d’un coup. L’essaim le choisit lui-même (vocabulaire compatible, mémoire suffisante) ; la réponse indique combien de propositions étaient justes. Désactivable dans les réglages.
- **Retour en arrière sûr** : si le moteur refuse une accélération, le modèle est relancé sans elle.
- **Threads uniquement sur les cœurs rapides** des téléphones et processeurs à cœurs performants et économes.
- **Modèles MoE** dans le catalogue : Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B – les connaissances d’un grand modèle à la vitesse d’un petit. Badge « MoE » dans la liste des modèles.
- **Modèles auxiliaires** dans le catalogue : Qwen2.5 0.5B et Llama 3.2 1B.
- **« auto » écarte les modèles trop lents** : s’il existe un choix plus rapide, l’essaim ne choisit pas un modèle qui donnerait moins de 2 tok/s sur un appareil (p. ex. il préfère un MoE à un gros modèle dense).

## 2026-12-10 – Windows : installateur et panneau dans le navigateur
- **Installateur `setup.exe`** pour Windows (x64, ARM64, x86) : sans droits d'administrateur, raccourci dans le menu Démarrer, raccourci sur le bureau et démarrage automatique au choix, désinstallation dans Paramètres → Applications. Les données de l'essaim restent sur le disque. La version portable (ZIP) reste disponible.
- **Le panneau de l'essaim s'ouvre dans le navigateur par défaut** au lieu d'une fenêtre séparée. L'application tourne en arrière-plan sous forme d'icône dans la zone de notification : double-clic pour ouvrir le panneau, clic droit pour le menu.
- L'application Windows n'a plus besoin de Microsoft Edge WebView2.
- Paramètres → Applications affiche la version actuelle, même après une mise à jour par l'essaim.
- La description de chaque version contient le journal des modifications et la liste des commits depuis la version précédente.

## 2026-12-10 – Un essaim plus rapide (bêta 48)
- Le planificateur attribue les tâches environ 24 fois plus vite (0,07 ms au lieu de 1,72 ms par ronde avec 8 appareils et 400 tâches).
- Le panneau web ne modifie que ce qui a changé lors de l'actualisation : les tableaux ne sautent plus, les éléments dépliés restent dépliés.
- Assemblage plus rapide des longues réponses du chat, ping teste les ports en parallèle, moins de calculs pour les comptes et l'état.
- Corrections : la barre d'état ne masque plus la barre de mise à jour ; bogue de concurrence supprimé dans le chat.
- Nouveaux tests : 3000 situations enregistrées du planificateur et un test de performance.

## 2026-12-09 – L'essaim se concentre sur l'IA (bêta 47)
- Suppression des services en conteneurs (Jellyfin, torrents, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, tunnel Cloudflare) avec l'installation de Podman, Docker et cloudflared, ainsi que des partages de fichiers (NAS).
- Restent : chat, modèles, cluster de modèles, mémoire et affinage, recherche sur internet, API, outils d'IA, fichiers de résultats, site web depuis GitHub, routines IA, outils réseau.
- Panneau entièrement traduit en anglais, espagnol, français, ukrainien, chinois et hindi.

## 2026-12-05 – Chargement des modèles, langues, mémoire de l'essaim (bêta 44)
- Le chargement d'un gros modèle (p. ex. depuis une clé USB) est visible dans Tableau de bord, Événements, Tâches et Chat ; l'essaim l'attend au lieu de déplacer la tâche.
- Le chat peut afficher la « réflexion » du modèle.
- Mises à jour « sans demander », activées depuis le coordinateur pour chaque appareil.
- Choix de la langue de l'application (détecte la langue du système) : polonais, anglais, chinois, hindi, espagnol, français, ukrainien.
- Fonctionne écran éteint.
- Mémoire de l'essaim (RAG) et préparation des données d'affinage (LoRA) – sans données sensibles ; recherche sur internet pour les modèles.

Modifications plus anciennes : README.md → „Nowości w 0.7.1”.
