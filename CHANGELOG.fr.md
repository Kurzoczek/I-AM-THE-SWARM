# Journal des modifications – I am THE SWARM

🇵🇱 [Polski](CHANGELOG.md) · 🇬🇧 [English](CHANGELOG.en.md) · 🇨🇳 [中文](CHANGELOG.zh.md) · 🇮🇳 [हिन्दी](CHANGELOG.hi.md) · 🇪🇸 [Español](CHANGELOG.es.md) · 🇺🇦 [Українська](CHANGELOG.uk.md)

Les modifications les plus récentes en haut. La première section est ajoutée automatiquement à la description de chaque version sur GitHub.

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
