# Archiwum opisów wydań – I am THE SWARM

Stan na 2026-12-28. Zapis obejmuje wszystkie 49 wydań znajdujące się wówczas w GitHub Releases. Kolejność według daty publikacji (najnowsze na górze); godziny UTC. Nie jest to lista aktualnych plików do pobrania. Historyczne instrukcje instalacji mogą być nieaktualne.

Oryginalne opisy zachowano, usuwając identyfikatory kont osobistych z treści i zastępując odnośniki do porównań nazwami tagów. Tam, gdzie opis zawierał wyłącznie informacje dystrybucyjne, dodano wiadomości commitów z porównania kolejnych opublikowanych wersji. Nie są to niezależnie zweryfikowane wyniki testów. W przypadku innej linii historii odnotowano ograniczenie.

Aktualny dziennik zmian: [CHANGELOG.md](../CHANGELOG.md).

## Wydanie v0.7.1-beta.70

- Tytuł: I am THE SWARM v0.7.1 beta 70
- Opublikowano: 2026-12-21T21:58:18Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-19 – Foldery modeli i import narzędzi
- Zakładki „Modele” i „Urządzenia” korzystają ze wspólnego domyślnego magazynu. Zmiana folderu nie przenosi plików. Ustawienia wyszukiwania i pobierania pozostają niezależne.
- Poprawiono obsługę ścieżek Unicode i walidację paczek ZIP/JSON. Dodano weryfikację kopiowania, wskazanie konfliktów nazw i przenoszenie pojedynczych modeli Whisper GGML z poprzedniego magazynu.
- **Po imporcie lub przeniesieniu sprawdź poprzedni folder każdego modelu.** Import tworzy kopię i zachowuje oryginał. Po próbie przeniesienia plik może pozostać w poprzednim folderze, np. przy konflikcie nazw. Przed usunięciem czegokolwiek sprawdź kompletność i działanie modelu w nowej lokalizacji. **Do poprawy w kolejnych wersjach:** automatyczne sprawdzanie i wyraźne wskazanie plików pozostawionych w poprzednim folderze.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-19 – Model folders and tool imports
- Models and Devices share one default model store. Switching folders moves no files. Search and download folders remain independent.
- Improved Unicode paths and ZIP/JSON validation. Added copy verification, name conflict details and moves for individual Whisper GGML models from the previous store.
- **Check each model’s previous folder after importing or moving it.** Import keeps the original by design. A move can leave the source in place, for example after a name conflict. Verify the new model is complete and works before deleting anything. **Planned fix:** automatically check for and clearly report files left in the previous folder.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-19 – 模型文件夹和工具导入
- “模型”和“设备”共用默认模型目录。更改目录不会移动文件，也不会更改搜索和下载目录。
- 改进了 Unicode 路径和 ZIP/JSON 验证。新增复制校验、同名冲突提示，并支持从原目录移动单个 Whisper GGML 模型。
- **导入或移动后，请检查每个模型的原文件夹。** 导入会保留原文件。同名冲突可能导致移动失败。删除前请确认新目录中的模型完整且可用。**后续版本计划改进：** 自动检查并明确列出原文件夹中剩余的文件。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-19 – मॉडल फ़ोल्डर और टूल आयात
- मॉडल और डिवाइस टैब एक ही डिफ़ॉल्ट मॉडल फ़ोल्डर का उपयोग करते हैं। इसे बदलने पर फ़ाइलें नहीं हटतीं या खिसकतीं और खोज व डाउनलोड फ़ोल्डर बने रहते हैं।
- Unicode पथ और ZIP/JSON जाँच में सुधार हुआ है। कॉपी की जाँच, एक जैसे नामों की सूचना और पिछले फ़ोल्डर से अलग-अलग Whisper GGML मॉडल स्थानांतरित करने की सुविधा जोड़ी गई है।
- **आयात या स्थानांतरण के बाद हर मॉडल का पिछला फ़ोल्डर जाँचें।** आयात मूल फ़ाइल रखता है। एक जैसे नाम होने पर स्थानांतरण रुक सकता है। कुछ भी मिटाने से पहले जाँचें कि नया मॉडल पूरा है और काम करता है। **अगले संस्करणों में सुधार:** पुराने फ़ोल्डर में बची फ़ाइलों की स्वचालित जाँच और स्पष्ट सूचना।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-19 – Carpetas de modelos e importación de herramientas
- Modelos y Dispositivos comparten la carpeta predeterminada. Cambiarla no mueve archivos ni modifica las carpetas de búsqueda y descarga.
- Se mejoraron las rutas Unicode y la validación ZIP/JSON. Se verifican las copias, se muestran los conflictos de nombres y se pueden mover modelos Whisper GGML individuales desde la carpeta anterior.
- **Comprueba la carpeta anterior de cada modelo tras importarlo o moverlo.** La importación conserva el original. Un conflicto de nombres puede impedir el traslado. Antes de borrar nada, comprueba que el modelo de destino esté completo y funcione. **Mejora pendiente:** detectar e indicar automáticamente los archivos que quedan en la carpeta anterior.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-19 – Dossiers des modèles et importation d’outils
- Modèles et Appareils partagent le dossier par défaut. Le changer ne déplace aucun fichier et préserve les dossiers de recherche et de téléchargement.
- Amélioration des chemins Unicode et de la validation ZIP/JSON. Vérification des copies, affichage des conflits de noms et déplacement individuel des modèles Whisper GGML depuis l’ancien dossier.
- **Après un import ou un déplacement, vérifiez l’ancien dossier de chaque modèle.** L’import conserve l’original. Un conflit de noms peut empêcher le déplacement. Avant toute suppression, vérifiez que le modèle à destination est complet et fonctionne. **Amélioration prévue :** détecter et signaler automatiquement les fichiers restés dans l’ancien dossier.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-19 – Папки моделей та імпорт інструментів
- Вкладки «Моделі» й «Пристрої» мають спільну типову папку. Її зміна не переміщує файли й не змінює папки пошуку та завантаження.
- Поліпшено підтримку шляхів Unicode і перевірку ZIP/JSON. Додано перевірку копій, відображення конфліктів назв і переміщення окремих моделей Whisper GGML з попередньої папки.
- **Після імпорту або переміщення перевірте попередню папку кожної моделі.** Імпорт зберігає оригінал. Конфлікт назв може завадити переміщенню. Перед видаленням перевірте повноту й роботу моделі в новій папці. **Заплановане виправлення:** автоматично виявляти й показувати файли, що залишились у попередній папці.


</details>

## Commity od v0.7.1-beta.69

- Update README.md (a0989dc)
- Modify build workflow for beta versioning logic (65e6840)

Pełna lista zmian (`v0.7.1-beta.69...v0.7.1-beta.70`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.69

- Tytuł: I am THE SWARM v0.7.1 beta 69
- Opublikowano: 2026-12-21T21:56:13Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-19 – Foldery modeli i import narzędzi
- Zakładki „Modele” i „Urządzenia” korzystają ze wspólnego domyślnego magazynu. Zmiana folderu nie przenosi plików. Ustawienia wyszukiwania i pobierania pozostają niezależne.
- Poprawiono obsługę ścieżek Unicode i walidację paczek ZIP/JSON. Dodano weryfikację kopiowania, wskazanie konfliktów nazw i przenoszenie pojedynczych modeli Whisper GGML z poprzedniego magazynu.
- **Po imporcie lub przeniesieniu sprawdź poprzedni folder każdego modelu.** Import tworzy kopię i zachowuje oryginał. Po próbie przeniesienia plik może pozostać w poprzednim folderze, np. przy konflikcie nazw. Przed usunięciem czegokolwiek sprawdź kompletność i działanie modelu w nowej lokalizacji. **Do poprawy w kolejnych wersjach:** automatyczne sprawdzanie i wyraźne wskazanie plików pozostawionych w poprzednim folderze.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-19 – Model folders and tool imports
- Models and Devices share one default model store. Switching folders moves no files. Search and download folders remain independent.
- Improved Unicode paths and ZIP/JSON validation. Added copy verification, name conflict details and moves for individual Whisper GGML models from the previous store.
- **Check each model’s previous folder after importing or moving it.** Import keeps the original by design. A move can leave the source in place, for example after a name conflict. Verify the new model is complete and works before deleting anything. **Planned fix:** automatically check for and clearly report files left in the previous folder.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-19 – 模型文件夹和工具导入
- “模型”和“设备”共用默认模型目录。更改目录不会移动文件，也不会更改搜索和下载目录。
- 改进了 Unicode 路径和 ZIP/JSON 验证。新增复制校验、同名冲突提示，并支持从原目录移动单个 Whisper GGML 模型。
- **导入或移动后，请检查每个模型的原文件夹。** 导入会保留原文件。同名冲突可能导致移动失败。删除前请确认新目录中的模型完整且可用。**后续版本计划改进：** 自动检查并明确列出原文件夹中剩余的文件。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-19 – मॉडल फ़ोल्डर और टूल आयात
- मॉडल और डिवाइस टैब एक ही डिफ़ॉल्ट मॉडल फ़ोल्डर का उपयोग करते हैं। इसे बदलने पर फ़ाइलें नहीं हटतीं या खिसकतीं और खोज व डाउनलोड फ़ोल्डर बने रहते हैं।
- Unicode पथ और ZIP/JSON जाँच में सुधार हुआ है। कॉपी की जाँच, एक जैसे नामों की सूचना और पिछले फ़ोल्डर से अलग-अलग Whisper GGML मॉडल स्थानांतरित करने की सुविधा जोड़ी गई है।
- **आयात या स्थानांतरण के बाद हर मॉडल का पिछला फ़ोल्डर जाँचें।** आयात मूल फ़ाइल रखता है। एक जैसे नाम होने पर स्थानांतरण रुक सकता है। कुछ भी मिटाने से पहले जाँचें कि नया मॉडल पूरा है और काम करता है। **अगले संस्करणों में सुधार:** पुराने फ़ोल्डर में बची फ़ाइलों की स्वचालित जाँच और स्पष्ट सूचना।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-19 – Carpetas de modelos e importación de herramientas
- Modelos y Dispositivos comparten la carpeta predeterminada. Cambiarla no mueve archivos ni modifica las carpetas de búsqueda y descarga.
- Se mejoraron las rutas Unicode y la validación ZIP/JSON. Se verifican las copias, se muestran los conflictos de nombres y se pueden mover modelos Whisper GGML individuales desde la carpeta anterior.
- **Comprueba la carpeta anterior de cada modelo tras importarlo o moverlo.** La importación conserva el original. Un conflicto de nombres puede impedir el traslado. Antes de borrar nada, comprueba que el modelo de destino esté completo y funcione. **Mejora pendiente:** detectar e indicar automáticamente los archivos que quedan en la carpeta anterior.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-19 – Dossiers des modèles et importation d’outils
- Modèles et Appareils partagent le dossier par défaut. Le changer ne déplace aucun fichier et préserve les dossiers de recherche et de téléchargement.
- Amélioration des chemins Unicode et de la validation ZIP/JSON. Vérification des copies, affichage des conflits de noms et déplacement individuel des modèles Whisper GGML depuis l’ancien dossier.
- **Après un import ou un déplacement, vérifiez l’ancien dossier de chaque modèle.** L’import conserve l’original. Un conflit de noms peut empêcher le déplacement. Avant toute suppression, vérifiez que le modèle à destination est complet et fonctionne. **Amélioration prévue :** détecter et signaler automatiquement les fichiers restés dans l’ancien dossier.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-19 – Папки моделей та імпорт інструментів
- Вкладки «Моделі» й «Пристрої» мають спільну типову папку. Її зміна не переміщує файли й не змінює папки пошуку та завантаження.
- Поліпшено підтримку шляхів Unicode і перевірку ZIP/JSON. Додано перевірку копій, відображення конфліктів назв і переміщення окремих моделей Whisper GGML з попередньої папки.
- **Після імпорту або переміщення перевірте попередню папку кожної моделі.** Імпорт зберігає оригінал. Конфлікт назв може завадити переміщенню. Перед видаленням перевірте повноту й роботу моделі в новій папці. **Заплановане виправлення:** автоматично виявляти й показувати файли, що залишились у попередній папці.


</details>

## Commity od v0.7.1-beta.67

- Build SWARM test beta with Android 10 startup fixes and RPC diagnostics (c652694)
- [android-only] [apk-only] Fix Android 10 startup and files dialog by guarding API 30 storage calls (ccca3a2)
- [android-only] Build required ARM64 core for debug APKs and isolate RPC and CPU checks (1cfebd8)
- [android-only] Verify installed x86 and x64 debug APKs for a minute and check Android ARM cores with QEMU userspace (3476781)
- ci: drop macOS arm64 Android emulator job (HVF unsupported on runners) (a9f73a5)

Pełna lista zmian (`v0.7.1-beta.67...v0.7.1-beta.69`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.67

- Tytuł: I am THE SWARM v0.7.1 beta 67
- Opublikowano: 2026-12-20T23:12:01Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-19 – Foldery modeli i import narzędzi
- Zakładki „Modele” i „Urządzenia” korzystają ze wspólnego domyślnego magazynu. Zmiana folderu nie przenosi plików. Ustawienia wyszukiwania i pobierania pozostają niezależne.
- Poprawiono obsługę ścieżek Unicode i walidację paczek ZIP/JSON. Dodano weryfikację kopiowania, wskazanie konfliktów nazw i przenoszenie pojedynczych modeli Whisper GGML z poprzedniego magazynu.
- **Po imporcie lub przeniesieniu sprawdź poprzedni folder każdego modelu.** Import tworzy kopię i zachowuje oryginał. Po próbie przeniesienia plik może pozostać w poprzednim folderze, np. przy konflikcie nazw. Przed usunięciem czegokolwiek sprawdź kompletność i działanie modelu w nowej lokalizacji. **Do poprawy w kolejnych wersjach:** automatyczne sprawdzanie i wyraźne wskazanie plików pozostawionych w poprzednim folderze.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-19 – Model folders and tool imports
- Models and Devices share one default model store. Switching folders moves no files. Search and download folders remain independent.
- Improved Unicode paths and ZIP/JSON validation. Added copy verification, name conflict details and moves for individual Whisper GGML models from the previous store.
- **Check each model’s previous folder after importing or moving it.** Import keeps the original by design. A move can leave the source in place, for example after a name conflict. Verify the new model is complete and works before deleting anything. **Planned fix:** automatically check for and clearly report files left in the previous folder.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-19 – 模型文件夹和工具导入
- “模型”和“设备”共用默认模型目录。更改目录不会移动文件，也不会更改搜索和下载目录。
- 改进了 Unicode 路径和 ZIP/JSON 验证。新增复制校验、同名冲突提示，并支持从原目录移动单个 Whisper GGML 模型。
- **导入或移动后，请检查每个模型的原文件夹。** 导入会保留原文件。同名冲突可能导致移动失败。删除前请确认新目录中的模型完整且可用。**后续版本计划改进：** 自动检查并明确列出原文件夹中剩余的文件。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-19 – मॉडल फ़ोल्डर और टूल आयात
- मॉडल और डिवाइस टैब एक ही डिफ़ॉल्ट मॉडल फ़ोल्डर का उपयोग करते हैं। इसे बदलने पर फ़ाइलें नहीं हटतीं या खिसकतीं और खोज व डाउनलोड फ़ोल्डर बने रहते हैं।
- Unicode पथ और ZIP/JSON जाँच में सुधार हुआ है। कॉपी की जाँच, एक जैसे नामों की सूचना और पिछले फ़ोल्डर से अलग-अलग Whisper GGML मॉडल स्थानांतरित करने की सुविधा जोड़ी गई है।
- **आयात या स्थानांतरण के बाद हर मॉडल का पिछला फ़ोल्डर जाँचें।** आयात मूल फ़ाइल रखता है। एक जैसे नाम होने पर स्थानांतरण रुक सकता है। कुछ भी मिटाने से पहले जाँचें कि नया मॉडल पूरा है और काम करता है। **अगले संस्करणों में सुधार:** पुराने फ़ोल्डर में बची फ़ाइलों की स्वचालित जाँच और स्पष्ट सूचना।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-19 – Carpetas de modelos e importación de herramientas
- Modelos y Dispositivos comparten la carpeta predeterminada. Cambiarla no mueve archivos ni modifica las carpetas de búsqueda y descarga.
- Se mejoraron las rutas Unicode y la validación ZIP/JSON. Se verifican las copias, se muestran los conflictos de nombres y se pueden mover modelos Whisper GGML individuales desde la carpeta anterior.
- **Comprueba la carpeta anterior de cada modelo tras importarlo o moverlo.** La importación conserva el original. Un conflicto de nombres puede impedir el traslado. Antes de borrar nada, comprueba que el modelo de destino esté completo y funcione. **Mejora pendiente:** detectar e indicar automáticamente los archivos que quedan en la carpeta anterior.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-19 – Dossiers des modèles et importation d’outils
- Modèles et Appareils partagent le dossier par défaut. Le changer ne déplace aucun fichier et préserve les dossiers de recherche et de téléchargement.
- Amélioration des chemins Unicode et de la validation ZIP/JSON. Vérification des copies, affichage des conflits de noms et déplacement individuel des modèles Whisper GGML depuis l’ancien dossier.
- **Après un import ou un déplacement, vérifiez l’ancien dossier de chaque modèle.** L’import conserve l’original. Un conflit de noms peut empêcher le déplacement. Avant toute suppression, vérifiez que le modèle à destination est complet et fonctionne. **Amélioration prévue :** détecter et signaler automatiquement les fichiers restés dans l’ancien dossier.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-19 – Папки моделей та імпорт інструментів
- Вкладки «Моделі» й «Пристрої» мають спільну типову папку. Її зміна не переміщує файли й не змінює папки пошуку та завантаження.
- Поліпшено підтримку шляхів Unicode і перевірку ZIP/JSON. Додано перевірку копій, відображення конфліктів назв і переміщення окремих моделей Whisper GGML з попередньої папки.
- **Після імпорту або переміщення перевірте попередню папку кожної моделі.** Імпорт зберігає оригінал. Конфлікт назв може завадити переміщенню. Перед видаленням перевірте повноту й роботу моделі в новій папці. **Заплановане виправлення:** автоматично виявляти й показувати файли, що залишились у попередній папці.


</details>

## Commity od v0.7.1-beta.65

- [android-only] Use explicit AVD locations and enable software CPU emulation on Apple Silicon (50d6ef6)
- [android-only] Install the approved Android ARM image and use software emulation (c8102df)
- Test core startup and HTTP readiness across OS and architecture targets (isolated, no release) (005573f)
- Update README.md (a0989dc)

Pełna lista zmian (`v0.7.1-beta.65...v0.7.1-beta.67`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.65

- Tytuł: I am THE SWARM v0.7.1
- Opublikowano: 2026-12-19T12:35:36Z
- Kanał w chwili archiwizacji: stabilny

### Pierwotny opis wydania

✅ Wersja stabilna (zatwierdzona po testach).

## Co nowego

### 2026-12-19 – Foldery modeli i import narzędzi
- Zakładki „Modele” i „Urządzenia” korzystają ze wspólnego domyślnego magazynu. Zmiana folderu nie przenosi plików. Ustawienia wyszukiwania i pobierania pozostają niezależne.
- Poprawiono obsługę ścieżek Unicode i walidację paczek ZIP/JSON. Dodano weryfikację kopiowania, wskazanie konfliktów nazw i przenoszenie pojedynczych modeli Whisper GGML z poprzedniego magazynu.
- **Po imporcie lub przeniesieniu sprawdź poprzedni folder każdego modelu.** Import tworzy kopię i zachowuje oryginał. Po próbie przeniesienia plik może pozostać w poprzednim folderze, np. przy konflikcie nazw. Przed usunięciem czegokolwiek sprawdź kompletność i działanie modelu w nowej lokalizacji. **Do poprawy w kolejnych wersjach:** automatyczne sprawdzanie i wyraźne wskazanie plików pozostawionych w poprzednim folderze.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-19 – Model folders and tool imports
- Models and Devices share one default model store. Switching folders moves no files. Search and download folders remain independent.
- Improved Unicode paths and ZIP/JSON validation. Added copy verification, name conflict details and moves for individual Whisper GGML models from the previous store.
- **Check each model’s previous folder after importing or moving it.** Import keeps the original by design. A move can leave the source in place, for example after a name conflict. Verify the new model is complete and works before deleting anything. **Planned fix:** automatically check for and clearly report files left in the previous folder.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-19 – 模型文件夹和工具导入
- “模型”和“设备”共用默认模型目录。更改目录不会移动文件，也不会更改搜索和下载目录。
- 改进了 Unicode 路径和 ZIP/JSON 验证。新增复制校验、同名冲突提示，并支持从原目录移动单个 Whisper GGML 模型。
- **导入或移动后，请检查每个模型的原文件夹。** 导入会保留原文件。同名冲突可能导致移动失败。删除前请确认新目录中的模型完整且可用。**后续版本计划改进：** 自动检查并明确列出原文件夹中剩余的文件。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-19 – मॉडल फ़ोल्डर और टूल आयात
- मॉडल और डिवाइस टैब एक ही डिफ़ॉल्ट मॉडल फ़ोल्डर का उपयोग करते हैं। इसे बदलने पर फ़ाइलें नहीं हटतीं या खिसकतीं और खोज व डाउनलोड फ़ोल्डर बने रहते हैं।
- Unicode पथ और ZIP/JSON जाँच में सुधार हुआ है। कॉपी की जाँच, एक जैसे नामों की सूचना और पिछले फ़ोल्डर से अलग-अलग Whisper GGML मॉडल स्थानांतरित करने की सुविधा जोड़ी गई है।
- **आयात या स्थानांतरण के बाद हर मॉडल का पिछला फ़ोल्डर जाँचें।** आयात मूल फ़ाइल रखता है। एक जैसे नाम होने पर स्थानांतरण रुक सकता है। कुछ भी मिटाने से पहले जाँचें कि नया मॉडल पूरा है और काम करता है। **अगले संस्करणों में सुधार:** पुराने फ़ोल्डर में बची फ़ाइलों की स्वचालित जाँच और स्पष्ट सूचना।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-19 – Carpetas de modelos e importación de herramientas
- Modelos y Dispositivos comparten la carpeta predeterminada. Cambiarla no mueve archivos ni modifica las carpetas de búsqueda y descarga.
- Se mejoraron las rutas Unicode y la validación ZIP/JSON. Se verifican las copias, se muestran los conflictos de nombres y se pueden mover modelos Whisper GGML individuales desde la carpeta anterior.
- **Comprueba la carpeta anterior de cada modelo tras importarlo o moverlo.** La importación conserva el original. Un conflicto de nombres puede impedir el traslado. Antes de borrar nada, comprueba que el modelo de destino esté completo y funcione. **Mejora pendiente:** detectar e indicar automáticamente los archivos que quedan en la carpeta anterior.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-19 – Dossiers des modèles et importation d’outils
- Modèles et Appareils partagent le dossier par défaut. Le changer ne déplace aucun fichier et préserve les dossiers de recherche et de téléchargement.
- Amélioration des chemins Unicode et de la validation ZIP/JSON. Vérification des copies, affichage des conflits de noms et déplacement individuel des modèles Whisper GGML depuis l’ancien dossier.
- **Après un import ou un déplacement, vérifiez l’ancien dossier de chaque modèle.** L’import conserve l’original. Un conflit de noms peut empêcher le déplacement. Avant toute suppression, vérifiez que le modèle à destination est complet et fonctionne. **Amélioration prévue :** détecter et signaler automatiquement les fichiers restés dans l’ancien dossier.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-19 – Папки моделей та імпорт інструментів
- Вкладки «Моделі» й «Пристрої» мають спільну типову папку. Її зміна не переміщує файли й не змінює папки пошуку та завантаження.
- Поліпшено підтримку шляхів Unicode і перевірку ZIP/JSON. Додано перевірку копій, відображення конфліктів назв і переміщення окремих моделей Whisper GGML з попередньої папки.
- **Після імпорту або переміщення перевірте попередню папку кожної моделі.** Імпорт зберігає оригінал. Конфлікт назв може завадити переміщенню. Перед видаленням перевірте повноту й роботу моделі в новій папці. **Заплановане виправлення:** автоматично виявляти й показувати файли, що залишились у попередній папці.


</details>

## Commity od v0.7.1-beta.62

- Unify model storage settings, improve native transfers, Unicode paths and ZIP/JSON tool imports (c6dc0f8)

Pełna lista zmian (`v0.7.1-beta.62...v0.7.1-beta.65`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.62

- Tytuł: I am THE SWARM v0.7.1
- Opublikowano: 2026-12-15T02:22:14Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

<h1><span>🐝 I am THE SWARM 0.7.1 — STABLE</span></h1><p><strong><span>15.12.2026 | Build 62 | Stable Release</span></strong></p><p><strong><span>🇵🇱 Polski · 🇬🇧 English · 🇨🇳 中文 · 🇮🇳 हिन्दी · 🇪🇸 Español · 🇫🇷 Français · 🇺🇦 Українська</span></strong></p><p><span>Nowe wydanie stabilne wprowadza rozbudowany interfejs użytkownika, nowoczesny obszar pracy z AI, inteligentne zarządzanie rozproszoną mocą obliczeniową oraz znaczące usprawnienia bezpieczeństwa i stabilności całego roju.</span></p><p><span>Wszystkie przedstawione zmiany dotyczą okresu od poprzedniego wydania stabilnego — build 50 z 10 grudnia 2026 r.</span></p>
Statystyki wydania | Wartość
-- | --
Nowe commity | 52
Zmienione pliki | 165
Dodane wiersze | 20 400
Usunięte wiersze | 5 509
Obsługiwane języki | 7

<p><span>Testy RPC wykorzystywały rzeczywiste procesy komunikujące się przez lokalne połączenia TLS. Test 1000 urządzeń obejmował interfejs pracujący na danych symulowanych.</span></p><p><span>Wyniki nie oznaczają przeprowadzenia testów na 1000 fizycznych urządzeń ani potwierdzenia wydajności rzeczywistej rozproszonej inferencji dużych modeli AI.</span></p><h2><span>🌐 16. Platformy</span></h2><p><span>Proces budowania GitHub Actions zakończył się pomyślnie dla wszystkich skonfigurowanych zadań wydania:</span></p><ul><li><p><span>Windows x64</span></p></li><li><p><span>Windows x86</span></p></li><li><p><span>Windows ARM64</span></p></li><li><p><span>Android</span></p></li><li><p><span>Linux</span></p></li></ul><p><span>Minimalna wersja macOS została podniesiona do macOS 12.</span></p><h2><span>🔮 17. Dalszy rozwój</span></h2><ul><li><p><span>Migracja klienta Windows do najnowszej wspieranej wersji .NET.</span></p></li><li><p><span>Testy fizycznych klastrów złożonych z komputerów i telefonów.</span></p></li><li><p><span>Niezależna weryfikacja rzeczywistej rozproszonej inferencji AI.</span></p></li><li><p><span>Dalsza optymalizacja komunikacji i wykorzystania zasobów.</span></p></li><li><p><span>Dalszy rozwój mechanizmów bezpieczeństwa.</span></p></li></ul><p><span>Przed aktualizacją zalecamy wykonanie kopii zapasowej konfiguracji i etapowe aktualizowanie urządzeń roju.</span></p><div><hr></div><p><span>&lt;details&gt;
&lt;summary&gt;🇬🇧 English — What's new&lt;/summary&gt;</span></p><h1><span>I am THE SWARM 0.7.1 — Stable Release</span></h1><p><strong><span>December 15, 2026 | Build 62</span></strong></p><p><span>Compared with the previous stable release, build 50, this update introduces 52 commits affecting 165 files, with 20,400 lines added and 5,509 removed.</span></p><h2><span>1. User interface and AI workspace</span></h2><ul><li><p><span>Redesigned AI workspace and improved sidebar.</span></p></li><li><p><span>Project and document management.</span></p></li><li><p><span>Expanded AI working modes and conversation history.</span></p></li><li><p><span>Automatic scroll-position restoration.</span></p></li><li><p><span>Conversation recovery without resubmitting requests.</span></p></li><li><p><span>Incremental response and task-progress updates.</span></p></li><li><p><span>Preservation of form values, selections and expanded sections.</span></p></li><li><p><span>Improved handling of image messages.</span></p></li><li><p><span>Responsive mobile layout, navigation and long-text wrapping.</span></p></li><li><p><span>Additional deletion confirmations.</span></p></li><li><p><span>More efficient interface rendering.</span></p></li></ul><h2><span>2. Multilingual support</span></h2><p><span>Updated interface translations, diagnostic messages, translation extraction tools and release histories.</span></p><p><span>Seven supported languages: Polish, English, Chinese, Hindi, Spanish, French and Ukrainian.</span></p><h2><span>3. Device management and monitoring</span></h2><p><span>Improved computing-power dashboard, device filtering, offline-device removal and device selection.</span></p><p><span>The interface distinguishes planned model allocation from loaded model partitions.</span></p><p><span>CPU monitoring now distinguishes whole-device CPU usage, measurable SWARM process usage and SWARM Core usage. Android uses available system counters or measurable application processes. Missing readings are not represented as zero.</span></p><p><span>A configurable CPU test supports thread count, workload, duration and cancellation without replacing the device's baseline calibration.</span></p><h2><span>4. AI models, downloads and LoRA</span></h2><ul><li><p><span>Local model-library scanning and registration without copying.</span></p></li><li><p><span>Model importing with SHA256 integrity verification.</span></p></li><li><p><span>Multipart GGUF support and source-change detection.</span></p></li><li><p><span>Improved model synchronization and protection against accidental deletion.</span></p></li><li><p><span>Download-list cleanup, automatic hiding, cancellation and resumption.</span></p></li><li><p><span>Prevention of duplicate simultaneous downloads.</span></p></li><li><p><span>GGUF metadata and LoRA adapter detection.</span></p></li><li><p><span>Local adapter and potential base-model discovery.</span></p></li><li><p><span>Shared download monitor for models and adapters.</span></p></li></ul><p><span>Metadata checks help identify incompatibilities but do not guarantee full weight compatibility.</span></p><h2><span>5. Distributed computing and memory</span></h2><p><span>Five computing modes: automatic, performance, balanced, economy and manual.</span></p><p><span>The scheduler considers device performance, memory bandwidth, current load, network costs and measured performance from completed single-device jobs.</span></p><p><span>Model data is allocated dynamically within device memory limits. The swarm can prefer local execution when additional network communication would outweigh distributed-computing benefits.</span></p><p><span>Physical memory, available memory and SWARM memory budgets are displayed separately. Busy RPC helpers are protected against conflicting assignments.</span></p><h2><span>6. RPC/TLS reliability</span></h2><p><span>Improved encrypted tunnels, connection cleanup, port-error handling, helper identity verification, failure detection and reconnection.</span></p><p><span>The scheduler responds more reliably to unavailable helpers and conflicting assignments.</span></p><h2><span>7. Security</span></h2><p><span>Fixed critical CSRF and DNS rebinding vulnerabilities. Added isolated previews of active documents, stricter administrator/operator permissions, protective HTTP headers, login protections and request limits.</span></p><p><span>Hidden website files are protected. API keys are compared in constant time, and log-download URLs no longer carry authorization keys.</span></p><p><span>Swarm state supports AES-256-GCM encryption with HKDF-SHA256 key derivation and legacy-data migration.</span></p><p><span>Session-bound ECDSA P-256 action signatures support replay protection and configurable off, audit and enforcement modes for supported operations.</span></p><p><span>State encryption is an additional protection layer, not a replacement for full-disk encryption.</span></p><h2><span>8. Safer updates</span></h2><p><span>Ed25519 release-signature verification, configurable trusted public keys, offline signing support and SHA256 integrity checks.</span></p><p><span>Staged canary updates process the coordinator last and stop when an updated device becomes unhealthy.</span></p><p><span>Automatic executable rollback is available on supported platforms.</span></p><p><span>Ed25519 enforcement requires a configured trusted key and is separate from APK signing.</span></p><h2><span>9. Resilience and diagnostics</span></h2><p><span>Fifty simulated failure scenarios cover coordinator failures, network partitions, interrupted engine responses, configuration corruption and interrupted downloads.</span></p><p><span>Improved task reassignment, configuration recovery, session synchronization, device rejoining and settings validation.</span></p><p><span>Expanded diagnostic logging, secret masking and authenticated log downloads with size limits.</span></p><p><span>Added independent verification tools for CPU telemetry and distributed results against standalone llama.cpp.</span></p><h2><span>10. Architecture and platforms</span></h2><p><span>Versioned data formats, automatic migrations, configuration backups, portable data migration and separation of HTML, JavaScript and workspace components.</span></p><p><span>Expanded documentation, Go 1.26 CI, regression tests and security scanning.</span></p><p><span>Successful build jobs: Windows x64, x86 and ARM64, Android and Linux. The minimum macOS version is now 12.</span></p><h2><span>11. Validation</span></h2><ul><li><p><span>Go static analysis, regression tests and race detection: PASS.</span></p></li><li><p><span>50 simulated failure scenarios: PASS.</span></p></li><li><p><span>RPC tunnel stress test: 4,000/4,000.</span></p></li><li><p><span>Scheduling tests with 10 and 100 logical nodes: PASS.</span></p></li><li><p><span>RPC with 10 logical nodes: 35/35 verified responses.</span></p></li><li><p><span>RPC with 100 logical nodes: 395/395 verified responses.</span></p></li><li><p><span>Helper failure and reconnection: PASS.</span></p></li><li><p><span>UI with 1,000 simulated devices: PASS.</span></p></li><li><p><span>jsdom, Playwright, CI security scanning and release workflow: PASS.</span></p></li></ul><p><span>RPC tests use real processes over local TLS connections. The 1,000-device test validates simulated interface data, not a physical 1,000-device cluster.</span></p><p><span>Real distributed inference benchmarks remain a separate validation stage.</span></p><h2><span>12. Roadmap</span></h2><p><span>Migration of the Windows client to a supported .NET version, physical-device cluster testing, independent inference verification, and further performance and security improvements.</span></p><p><span>Back up your configuration and update swarm devices in stages.</span></p><p><span>&lt;/details&gt;</span></p><div><hr></div><p><span>&lt;details&gt;
&lt;summary&gt;🇨🇳 中文 — 更新内容&lt;/summary&gt;</span></p><h1><span>I am THE SWARM 0.7.1 — 正式稳定版</span></h1><p><strong><span>2026 年 12 月 15 日 | Build 62</span></strong></p><p><span>与上一稳定版本 Build 50 相比，本次更新包含 52 次提交、165 个变更文件，新增 20,400 行，删除 5,509 行。</span></p><h2><span>1. 用户界面与 AI 工作区</span></h2><ul><li><p><span>全新的 AI 工作区和改进的侧边栏。</span></p></li><li><p><span>项目、文档及 AI 工作模式管理。</span></p></li><li><p><span>扩展对话历史记录。</span></p></li><li><p><span>自动恢复滚动位置，无需重新提交请求即可恢复对话。</span></p></li><li><p><span>增量显示回答和任务进度。</span></p></li><li><p><span>刷新时保留表单、选中状态和展开内容。</span></p></li><li><p><span>改进图片消息处理。</span></p></li><li><p><span>优化移动设备布局、导航及长文本换行。</span></p></li><li><p><span>增加删除确认，提升界面渲染效率。</span></p></li></ul><h2><span>2. 多语言支持</span></h2><p><span>更新界面翻译、诊断消息、翻译提取工具及多语言更新日志。</span></p><p><span>支持波兰语、英语、中文、印地语、西班牙语、法语和乌克兰语。</span></p><h2><span>3. 设备管理与性能监控</span></h2><p><span>改进算力面板、设备筛选、离线设备移除及设备详情切换。</span></p><p><span>区分计划中的模型分配与实际加载的模型分片。</span></p><p><span>分别显示整台设备、可测量的 SWARM 进程以及 SWARM Core 的 CPU 使用率。Android 根据系统权限使用可用的系统计数器或应用进程数据。缺少数据时不再显示为零。</span></p><p><span>新增可配置的 CPU 测试，支持线程数、负载、持续时间及取消操作，不覆盖基础性能校准。</span></p><h2><span>4. AI 模型、下载与 LoRA</span></h2><ul><li><p><span>扫描本地模型库，无需复制即可注册模型。</span></p></li><li><p><span>导入模型时使用 SHA256 校验完整性。</span></p></li><li><p><span>支持多文件 GGUF 模型及源文件变更检测。</span></p></li><li><p><span>改进模型同步和防误删除机制。</span></p></li><li><p><span>下载列表清理、自动隐藏、取消及恢复。</span></p></li><li><p><span>防止同时重复下载同一文件。</span></p></li><li><p><span>GGUF 元数据及 LoRA 适配器识别。</span></p></li><li><p><span>搜索本地适配器和潜在兼容的基础模型。</span></p></li><li><p><span>模型与适配器共享下载监视器。</span></p></li></ul><p><span>元数据检查有助于发现不兼容问题，但不能保证模型权重完全兼容。</span></p><h2><span>5. 分布式计算与内存</span></h2><p><span>提供自动、性能优先、均衡、节能和手动五种计算模式。</span></p><p><span>调度器综合考虑设备性能、内存带宽、当前负载、网络通信成本和单设备已完成任务的实测性能。</span></p><p><span>根据各设备的内存限制动态分配模型数据。当网络通信成本超过分布式计算收益时，可以优先选择本地计算。</span></p><p><span>分别显示物理内存、可用内存及 SWARM 内存预算，避免向繁忙的 RPC 节点分配冲突任务。</span></p><h2><span>6. RPC/TLS 稳定性</span></h2><p><span>改进加密通信隧道、连接释放、端口错误处理、辅助节点身份验证、故障检测和重新连接。</span></p><p><span>增强调度器对辅助节点失效的处理能力。</span></p><h2><span>7. 安全性</span></h2><p><span>修复严重的 CSRF 和 DNS 重绑定漏洞。</span></p><p><span>增加主动内容文件的隔离预览、管理员和操作员权限控制、HTTP 安全响应头、登录保护及请求限制。</span></p><p><span>保护托管网站隐藏文件，采用恒定时间 API 密钥比较，日志下载地址不再包含授权密钥。</span></p><p><span>使用 AES-256-GCM 和 HKDF-SHA256 保护蜂群状态，并支持旧数据迁移。</span></p><p><span>支持与会话绑定的 ECDSA P-256 操作签名、防重放机制以及关闭、审计和强制验证模式。</span></p><p><span>状态加密属于额外保护措施，不能替代全磁盘加密。</span></p><h2><span>8. 更安全的更新</span></h2><p><span>支持 Ed25519 更新签名、可信公钥配置、离线签名及 SHA256 完整性校验。</span></p><p><span>采用金丝雀式分阶段更新，协调节点最后更新。发现设备异常时停止后续更新。</span></p><p><span>在支持的平台上提供自动回滚。</span></p><p><span>强制 Ed25519 验证需要配置可信公钥，与 APK 签名机制相互独立。</span></p><h2><span>9. 故障恢复与诊断</span></h2><p><span>完成 50 种模拟故障场景测试，包括协调节点故障、网络分区、引擎响应中断、配置损坏和下载中断。</span></p><p><span>改进任务重新分配、配置恢复、会话同步、设备重新加入及设置验证。</span></p><p><span>扩展诊断日志、敏感信息遮蔽、授权日志下载和大小限制。</span></p><p><span>新增独立验证工具，用于比较 CPU 遥测数据及独立 llama.cpp 的计算结果。</span></p><h2><span>10. 架构与平台</span></h2><p><span>数据格式版本管理、自动迁移、配置备份、便携式数据迁移，以及 HTML、JavaScript 与工作区组件分离。</span></p><p><span>扩展技术文档、回归测试和安全扫描，CI 更新至 Go 1.26。</span></p><p><span>Windows x64、x86、ARM64、Android 和 Linux 构建任务均成功完成。macOS 最低版本提升至 12。</span></p><h2><span>11. 测试结果</span></h2><ul><li><p><span>Go 静态分析、回归测试和竞态检测：通过。</span></p></li><li><p><span>50 种模拟故障场景：通过。</span></p></li><li><p><span>RPC 压力测试：4,000/4,000。</span></p></li><li><p><span>10 和 100 个逻辑节点调度测试：通过。</span></p></li><li><p><span>10 个逻辑节点 RPC：35/35。</span></p></li><li><p><span>100 个逻辑节点 RPC：395/395。</span></p></li><li><p><span>辅助节点故障和重新连接：通过。</span></p></li><li><p><span>1,000 个模拟设备界面测试：通过。</span></p></li><li><p><span>jsdom、Playwright、CI 安全扫描和发布流程：通过。</span></p></li></ul><p><span>RPC 测试使用真实进程和本地 TLS 连接。1,000 个设备测试仅验证模拟界面数据，并不代表实际连接了 1,000 台物理设备。</span></p><p><span>真实分布式大模型推理性能仍需独立验证。</span></p><h2><span>12. 后续计划</span></h2><p><span>将 Windows 客户端迁移至受支持的 .NET 版本，开展物理设备集群测试、独立推理验证，并进一步优化性能与安全性。</span></p><p><span>建议更新前备份配置，并分阶段更新设备。</span></p><p><span>&lt;/details&gt;</span></p><div><hr></div><p><span>&lt;details&gt;
&lt;summary&gt;🇮🇳 हिन्दी — नया क्या है&lt;/summary&gt;</span></p><h1><span>I am THE SWARM 0.7.1 — स्थिर संस्करण</span></h1><p><strong><span>15 दिसंबर 2026 | Build 62</span></strong></p><p><span>पिछले स्थिर संस्करण Build 50 की तुलना में 52 कमिट, 165 बदली हुई फ़ाइलें, 20,400 नई पंक्तियाँ और 5,509 हटाई गई पंक्तियाँ।</span></p><h2><span>1. यूज़र इंटरफ़ेस और AI कार्यक्षेत्र</span></h2><ul><li><p><span>नया AI कार्यक्षेत्र और बेहतर साइडबार।</span></p></li><li><p><span>प्रोजेक्ट, दस्तावेज़ और AI कार्य मोड का प्रबंधन।</span></p></li><li><p><span>विस्तृत बातचीत इतिहास।</span></p></li><li><p><span>स्क्रॉल स्थिति की स्वतः बहाली।</span></p></li><li><p><span>अनुरोध दोबारा भेजे बिना बातचीत की पुनर्प्राप्ति।</span></p></li><li><p><span>उत्तरों और कार्य प्रगति का क्रमिक अपडेट।</span></p></li><li><p><span>फ़ॉर्म, चयन और खुले अनुभागों की स्थिति सुरक्षित रखना।</span></p></li><li><p><span>चित्र संदेशों का बेहतर प्रबंधन।</span></p></li><li><p><span>मोबाइल लेआउट, नेविगेशन और लंबे पाठ का बेहतर प्रदर्शन।</span></p></li><li><p><span>हटाने से पहले अतिरिक्त पुष्टि और अधिक कुशल रेंडरिंग।</span></p></li></ul><h2><span>2. बहुभाषी समर्थन</span></h2><p><span>इंटरफ़ेस अनुवाद, डायग्नोस्टिक संदेश, अनुवाद उपकरण और बदलावों का इतिहास अपडेट किया गया।</span></p><p><span>सात भाषाएँ: पोलिश, अंग्रेज़ी, चीनी, हिन्दी, स्पेनिश, फ़्रेंच और यूक्रेनी।</span></p><h2><span>3. डिवाइस प्रबंधन और CPU निगरानी</span></h2><p><span>बेहतर कंप्यूटिंग डैशबोर्ड, डिवाइस फ़िल्टर, ऑफ़लाइन डिवाइस हटाने और डिवाइस विवरण बदलने की सुविधा।</span></p><p><span>मॉडल के नियोजित विभाजन और वास्तव में लोड हुए हिस्सों को अलग दिखाया जाता है।</span></p><p><span>पूरे डिवाइस, मापे जा सकने वाले SWARM प्रोसेस और SWARM Core के CPU उपयोग के अलग-अलग संकेतक।</span></p><p><span>Android उपलब्ध सिस्टम काउंटर या ऐप प्रोसेस के माप का उपयोग करता है। अनुपलब्ध डेटा को शून्य नहीं दिखाया जाता।</span></p><p><span>CPU परीक्षण में थ्रेड संख्या, लोड और अवधि चुन सकते हैं। परीक्षण रद्द किया जा सकता है और मूल प्रदर्शन कैलिब्रेशन नहीं बदलता।</span></p><h2><span>4. AI मॉडल, डाउनलोड और LoRA</span></h2><ul><li><p><span>स्थानीय मॉडल लाइब्रेरी स्कैन और बिना कॉपी किए मॉडल पंजीकरण।</span></p></li><li><p><span>SHA256 अखंडता जाँच के साथ मॉडल आयात।</span></p></li><li><p><span>बहु-फ़ाइल GGUF मॉडल और स्रोत फ़ाइल परिवर्तनों की पहचान।</span></p></li><li><p><span>मॉडल सिंक्रोनाइज़ेशन और आकस्मिक हटाने से बेहतर सुरक्षा।</span></p></li><li><p><span>डाउनलोड सूची की सफ़ाई, स्वतः छिपाना, रद्द करना और फिर शुरू करना।</span></p></li><li><p><span>एक ही फ़ाइल के समानांतर दोहराए गए डाउनलोड की रोकथाम।</span></p></li><li><p><span>GGUF मेटाडेटा और LoRA एडाप्टर पहचान।</span></p></li><li><p><span>स्थानीय एडाप्टर और संभावित संगत बेस मॉडल की खोज।</span></p></li><li><p><span>मॉडल और एडाप्टर के लिए साझा डाउनलोड मॉनिटर।</span></p></li></ul><p><span>मेटाडेटा जाँच संभावित असंगतियाँ पहचानती है, लेकिन मॉडल वेट की पूर्ण संगतता की गारंटी नहीं देती।</span></p><h2><span>5. वितरित कंप्यूटिंग और मेमोरी</span></h2><p><span>पाँच मोड: स्वचालित, उच्च प्रदर्शन, संतुलित, किफ़ायती और मैनुअल।</span></p><p><span>शेड्यूलर डिवाइस प्रदर्शन, मेमोरी बैंडविड्थ, वर्तमान लोड, नेटवर्क लागत और सफल एकल-डिवाइस कार्यों के मापे गए प्रदर्शन को ध्यान में रखता है।</span></p><p><span>डिवाइस की मेमोरी सीमाओं के भीतर मॉडल डेटा का गतिशील आवंटन। नेटवर्क लागत अधिक होने पर स्थानीय कंप्यूटिंग को प्राथमिकता दी जा सकती है।</span></p><p><span>भौतिक RAM, उपलब्ध RAM और SWARM मेमोरी बजट अलग-अलग दिखाए जाते हैं। व्यस्त RPC सहायक को विरोधी कार्य आवंटन से बचाया जाता है।</span></p><h2><span>6. RPC/TLS स्थिरता</span></h2><p><span>एन्क्रिप्टेड टनल, कनेक्शन बंद करने, पोर्ट त्रुटियों, सहायक डिवाइस पहचान, विफलता पहचान और पुनः कनेक्शन में सुधार।</span></p><p><span>सहायक डिवाइस विफल होने पर शेड्यूलर बेहतर प्रतिक्रिया देता है।</span></p><h2><span>7. सुरक्षा</span></h2><p><span>गंभीर CSRF और DNS rebinding कमजोरियाँ ठीक की गईं।</span></p><p><span>सक्रिय सामग्री का पृथक पूर्वावलोकन, बेहतर एडमिन/ऑपरेटर अधिकार नियंत्रण, सुरक्षित HTTP हेडर, लॉगिन सुरक्षा और अनुरोध सीमाएँ।</span></p><p><span>छिपी वेबसाइट फ़ाइलों की सुरक्षा, स्थिर समय में API कुंजी तुलना और लॉग डाउनलोड URL से प्राधिकरण कुंजी हटाना।</span></p><p><span>AES-256-GCM और HKDF-SHA256 के साथ SWARM स्थिति का एन्क्रिप्शन तथा पुराने डेटा का माइग्रेशन।</span></p><p><span>सत्र से जुड़े ECDSA P-256 हस्ताक्षर, रीप्ले सुरक्षा और समर्थित कार्यों के लिए बंद, ऑडिट तथा अनिवार्य सत्यापन मोड।</span></p><p><span>स्थिति एन्क्रिप्शन अतिरिक्त सुरक्षा है, पूर्ण डिस्क एन्क्रिप्शन का विकल्प नहीं।</span></p><h2><span>8. सुरक्षित अपडेट</span></h2><p><span>Ed25519 हस्ताक्षर सत्यापन, विश्वसनीय सार्वजनिक कुंजी, ऑफ़लाइन हस्ताक्षर और SHA256 अखंडता जाँच।</span></p><p><span>चरणबद्ध कैनरी अपडेट में समन्वयक सबसे अंत में अपडेट होता है। किसी डिवाइस की विफलता पर आगे के अपडेट रुक जाते हैं।</span></p><p><span>समर्थित प्लेटफ़ॉर्म पर स्वचालित रोलबैक।</span></p><p><span>अनिवार्य Ed25519 सत्यापन के लिए विश्वसनीय कुंजी आवश्यक है। यह APK हस्ताक्षर से स्वतंत्र है।</span></p><h2><span>9. विफलता से पुनर्प्राप्ति और डायग्नोस्टिक्स</span></h2><p><span>50 सिम्युलेटेड विफलता परिदृश्यों का परीक्षण: समन्वयक, नेटवर्क, इंजन, कॉन्फ़िगरेशन और डाउनलोड विफलताएँ।</span></p><p><span>कार्य पुनः आवंटन, कॉन्फ़िगरेशन रिकवरी, सत्र सिंक्रोनाइज़ेशन, डिवाइस पुनः जुड़ने और सेटिंग सत्यापन में सुधार।</span></p><p><span>विस्तृत लॉग, गोपनीय जानकारी छिपाना, अधिकृत लॉग डाउनलोड और आकार सीमाएँ।</span></p><p><span>CPU टेलीमेट्री तथा स्वतंत्र llama.cpp परिणामों की तुलना के लिए नए सत्यापन उपकरण।</span></p><h2><span>10. आर्किटेक्चर और प्लेटफ़ॉर्म</span></h2><p><span>डेटा फ़ॉर्मेट वर्ज़निंग, स्वतः माइग्रेशन, कॉन्फ़िगरेशन बैकअप, पोर्टेबल डेटा माइग्रेशन और HTML/JavaScript कार्यक्षेत्र का पृथक्करण।</span></p><p><span>Go 1.26 CI, विस्तृत दस्तावेज़, रिग्रेशन टेस्ट और सुरक्षा स्कैन।</span></p><p><span>Windows x64, x86, ARM64, Android और Linux बिल्ड सफल। न्यूनतम macOS संस्करण अब 12 है।</span></p><h2><span>11. परीक्षण परिणाम</span></h2><ul><li><p><span>Go विश्लेषण, रिग्रेशन और रेस डिटेक्शन: सफल।</span></p></li><li><p><span>50 सिम्युलेटेड विफलताएँ: सफल।</span></p></li><li><p><span>RPC परीक्षण: 4,000/4,000।</span></p></li><li><p><span>10 और 100 लॉजिकल नोड शेड्यूलिंग: सफल।</span></p></li><li><p><span>10 नोड RPC: 35/35।</span></p></li><li><p><span>100 नोड RPC: 395/395।</span></p></li><li><p><span>सहायक विफलता और पुनः कनेक्शन: सफल।</span></p></li><li><p><span>1,000 सिम्युलेटेड डिवाइस इंटरफ़ेस: सफल।</span></p></li><li><p><span>jsdom, Playwright, CI सुरक्षा स्कैन और रिलीज़ प्रक्रिया: सफल।</span></p></li></ul><p><span>RPC परीक्षण वास्तविक प्रोसेस और स्थानीय TLS कनेक्शन पर आधारित हैं। 1,000 डिवाइस का परीक्षण सिम्युलेटेड इंटरफ़ेस का है, भौतिक क्लस्टर का नहीं।</span></p><p><span>वास्तविक वितरित AI इन्फ़रेंस का प्रदर्शन अलग से सत्यापित किया जाएगा।</span></p><h2><span>12. आगे की योजना</span></h2><p><span>Windows क्लाइंट को समर्थित .NET संस्करण पर माइग्रेट करना, भौतिक डिवाइस क्लस्टर परीक्षण, स्वतंत्र इन्फ़रेंस सत्यापन तथा प्रदर्शन और सुरक्षा में सुधार।</span></p><p><span>अपडेट से पहले कॉन्फ़िगरेशन का बैकअप लें और डिवाइस चरणबद्ध तरीके से अपडेट करें।</span></p><p><span>&lt;/details&gt;</span></p><div><hr></div><p><span>&lt;details&gt;
&lt;summary&gt;🇪🇸 Español — Novedades&lt;/summary&gt;</span></p><h1><span>I am THE SWARM 0.7.1 — Versión estable</span></h1><p><strong><span>15 de diciembre de 2026 | Build 62</span></strong></p><p><span>Respecto a la versión estable anterior, build 50: 52 commits, 165 archivos modificados, 20.400 líneas añadidas y 5.509 eliminadas.</span></p><h2><span>1. Interfaz y espacio de trabajo con IA</span></h2><p><span>Nuevo espacio de trabajo, barra lateral mejorada, gestión de proyectos y documentos, modos de trabajo y ampliación del historial de conversaciones.</span></p><p><span>Restauración de la posición de desplazamiento y recuperación de conversaciones sin reenviar solicitudes.</span></p><p><span>Actualización incremental de respuestas y progreso, conservación de formularios y secciones abiertas, mejor gestión de imágenes, diseño móvil, navegación y confirmaciones de eliminación.</span></p><h2><span>2. Compatibilidad multilingüe</span></h2><p><span>Traducciones de la interfaz, mensajes de diagnóstico, herramientas de extracción e historiales de cambios actualizados.</span></p><p><span>Siete idiomas: polaco, inglés, chino, hindi, español, francés y ucraniano.</span></p><h2><span>3. Gestión de dispositivos y CPU</span></h2><p><span>Panel de potencia de cálculo mejorado, filtros, eliminación de dispositivos desconectados y selección de dispositivos.</span></p><p><span>Distinción entre la distribución planificada del modelo y las partes realmente cargadas.</span></p><p><span>Medición independiente de CPU del dispositivo, procesos medibles de SWARM y SWARM Core.</span></p><p><span>Android utiliza los contadores disponibles o las mediciones de sus procesos. Los datos no disponibles no se muestran como cero.</span></p><p><span>Prueba configurable de CPU con número de hilos, carga, duración y cancelación, sin sustituir la calibración básica.</span></p><h2><span>4. Modelos, descargas y LoRA</span></h2><ul><li><p><span>Escaneo de la biblioteca local y registro sin copiar datos.</span></p></li><li><p><span>Importación con verificación SHA256.</span></p></li><li><p><span>Modelos GGUF de varias partes y detección de cambios en el origen.</span></p></li><li><p><span>Mejor sincronización y protección contra eliminaciones accidentales.</span></p></li><li><p><span>Limpieza, ocultación automática, cancelación y reanudación de descargas.</span></p></li><li><p><span>Prevención de descargas simultáneas duplicadas.</span></p></li><li><p><span>Reconocimiento de metadatos GGUF y adaptadores LoRA.</span></p></li><li><p><span>Búsqueda local de adaptadores y posibles modelos base compatibles.</span></p></li><li><p><span>Monitor compartido de descargas.</span></p></li></ul><p><span>Los metadatos permiten detectar incompatibilidades, pero no garantizan la compatibilidad completa de los pesos.</span></p><h2><span>5. Computación distribuida y memoria</span></h2><p><span>Cinco modos: automático, rendimiento, equilibrado, económico y manual.</span></p><p><span>El planificador considera rendimiento, ancho de banda de memoria, carga, coste de red y mediciones de tareas completadas en dispositivos individuales.</span></p><p><span>Distribución dinámica de los datos del modelo dentro de los límites de memoria. Se puede preferir la ejecución local cuando la comunicación distribuida resulte más costosa.</span></p><p><span>Memoria física, disponible y presupuesto SWARM diferenciados. Protección de auxiliares RPC ocupados frente a asignaciones incompatibles.</span></p><h2><span>6. Estabilidad RPC/TLS</span></h2><p><span>Mejoras en túneles cifrados, cierre de conexiones, errores de puertos, identidad de auxiliares, detección de fallos y reconexión.</span></p><p><span>El planificador responde mejor a la pérdida de auxiliares.</span></p><h2><span>7. Seguridad</span></h2><p><span>Corrección de vulnerabilidades críticas CSRF y DNS rebinding.</span></p><p><span>Previsualización aislada de contenido activo, permisos de administrador y operador más estrictos, cabeceras HTTP protectoras, seguridad de inicio de sesión y límites de solicitudes.</span></p><p><span>Protección de archivos web ocultos, comparación de claves API en tiempo constante y eliminación de claves de autorización de las URL de descarga de registros.</span></p><p><span>Cifrado del estado con AES-256-GCM y HKDF-SHA256, con migración de datos anteriores.</span></p><p><span>Firmas ECDSA P-256 vinculadas a la sesión, protección contra repetición y modos desactivado, auditoría y aplicación obligatoria para operaciones compatibles.</span></p><p><span>El cifrado del estado no sustituye al cifrado completo del disco.</span></p><h2><span>8. Actualizaciones más seguras</span></h2><p><span>Firmas Ed25519, claves públicas de confianza configurables, firma sin conexión y comprobación SHA256.</span></p><p><span>Actualizaciones por fases mediante canary deployment, con el coordinador al final. El despliegue se detiene si un dispositivo actualizado falla.</span></p><p><span>Restauración automática del ejecutable anterior en plataformas compatibles.</span></p><p><span>La verificación obligatoria Ed25519 requiere configurar una clave de confianza y es independiente de la firma APK.</span></p><h2><span>9. Resiliencia y diagnóstico</span></h2><p><span>50 escenarios de fallos simulados: coordinador, red, motor, configuración y descargas.</span></p><p><span>Mejor reasignación de tareas, recuperación de configuraciones, sincronización de sesiones, reincorporación de dispositivos y validación de ajustes.</span></p><p><span>Registros ampliados, ocultación de secretos, descargas autenticadas y límites de tamaño.</span></p><p><span>Herramientas independientes para comparar la telemetría CPU y los resultados distribuidos con llama.cpp independiente.</span></p><h2><span>10. Arquitectura y plataformas</span></h2><p><span>Versionado de datos, migraciones automáticas, copias de configuración, migración portátil y separación de HTML, JavaScript y espacio de trabajo.</span></p><p><span>CI con Go 1.26, documentación ampliada, pruebas de regresión y análisis de seguridad.</span></p><p><span>Compilaciones correctas para Windows x64, x86 y ARM64, Android y Linux. La versión mínima de macOS pasa a ser 12.</span></p><h2><span>11. Pruebas</span></h2><ul><li><p><span>Análisis Go, regresión y detector de carreras: correctos.</span></p></li><li><p><span>50 escenarios simulados de fallos: correctos.</span></p></li><li><p><span>Estrés RPC: 4.000/4.000.</span></p></li><li><p><span>Planificación de 10 y 100 nodos lógicos: correcta.</span></p></li><li><p><span>RPC con 10 nodos: 35/35.</span></p></li><li><p><span>RPC con 100 nodos: 395/395.</span></p></li><li><p><span>Fallo y reincorporación de auxiliares: correctos.</span></p></li><li><p><span>Interfaz con 1.000 dispositivos simulados: correcta.</span></p></li><li><p><span>jsdom, Playwright, análisis de seguridad CI y publicación: correctos.</span></p></li></ul><p><span>Las pruebas RPC utilizan procesos reales con TLS local. La prueba de 1.000 dispositivos valida la interfaz con datos simulados, no un clúster físico.</span></p><p><span>El rendimiento de la inferencia distribuida real requiere una validación independiente.</span></p><h2><span>12. Próximos pasos</span></h2><p><span>Migración del cliente Windows a una versión compatible de .NET, pruebas con dispositivos físicos, verificación independiente de inferencia y mejoras de rendimiento y seguridad.</span></p><p><span>Realice una copia de la configuración y actualice los dispositivos por fases.</span></p><p><span>&lt;/details&gt;</span></p><div><hr></div><p><span>&lt;details&gt;
&lt;summary&gt;🇫🇷 Français — Nouveautés&lt;/summary&gt;</span></p><h1><span>I am THE SWARM 0.7.1 — Version stable</span></h1><p><strong><span>15 décembre 2026 | Build 62</span></strong></p><p><span>Par rapport à la version stable précédente, build 50 : 52 commits, 165 fichiers modifiés, 20 400 lignes ajoutées et 5 509 supprimées.</span></p><h2><span>1. Interface et espace de travail IA</span></h2><p><span>Nouvel espace de travail, barre latérale améliorée, gestion des projets et documents, modes de travail IA et historique enrichi.</span></p><p><span>Restauration du défilement et récupération des conversations sans renvoyer les requêtes.</span></p><p><span>Mises à jour progressives des réponses et tâches, conservation des formulaires et sections ouvertes, meilleure gestion des images, affichage mobile, navigation et confirmations de suppression.</span></p><h2><span>2. Prise en charge multilingue</span></h2><p><span>Mise à jour des traductions, messages de diagnostic, outils d'extraction et historiques des modifications.</span></p><p><span>Sept langues : polonais, anglais, chinois, hindi, espagnol, français et ukrainien.</span></p><h2><span>3. Gestion des appareils et surveillance CPU</span></h2><p><span>Tableau de puissance de calcul amélioré, filtrage, suppression des appareils hors ligne et sélection des appareils.</span></p><p><span>Distinction entre la répartition prévue et les parties réellement chargées du modèle.</span></p><p><span>Mesures distinctes du CPU global, des processus SWARM mesurables et de SWARM Core.</span></p><p><span>Android utilise les compteurs disponibles ou les mesures des processus applicatifs. Une mesure indisponible n'est pas affichée comme zéro.</span></p><p><span>Test CPU configurable : threads, charge, durée et annulation, sans remplacer la calibration de référence.</span></p><h2><span>4. Modèles, téléchargements et LoRA</span></h2><ul><li><p><span>Analyse de la bibliothèque locale et enregistrement sans copie.</span></p></li><li><p><span>Importation avec contrôle SHA256.</span></p></li><li><p><span>GGUF multifichiers et détection des modifications à la source.</span></p></li><li><p><span>Synchronisation améliorée et protection contre les suppressions accidentelles.</span></p></li><li><p><span>Nettoyage, masquage automatique, annulation et reprise des téléchargements.</span></p></li><li><p><span>Prévention des téléchargements simultanés en double.</span></p></li><li><p><span>Détection des métadonnées GGUF et adaptateurs LoRA.</span></p></li><li><p><span>Recherche locale d'adaptateurs et de modèles de base potentiellement compatibles.</span></p></li><li><p><span>Moniteur de téléchargement partagé.</span></p></li></ul><p><span>La vérification des métadonnées aide à détecter les incompatibilités, sans garantir la compatibilité complète des poids.</span></p><h2><span>5. Calcul distribué et mémoire</span></h2><p><span>Cinq modes : automatique, performance, équilibré, économique et manuel.</span></p><p><span>L'ordonnanceur tient compte des performances, de la bande passante mémoire, de la charge, du coût réseau et des performances mesurées sur les tâches terminées par un seul appareil.</span></p><p><span>Répartition dynamique des données du modèle selon les limites mémoire. Le calcul local peut être privilégié lorsque le coût réseau dépasse les avantages de la distribution.</span></p><p><span>Distinction entre mémoire physique, disponible et budget SWARM. Protection des assistants RPC occupés contre les affectations incompatibles.</span></p><h2><span>6. Stabilité RPC/TLS</span></h2><p><span>Amélioration des tunnels chiffrés, de la fermeture des connexions, des erreurs de ports, de l'identification des assistants, de la détection des pannes et de la reconnexion.</span></p><p><span>Meilleure réaction de l'ordonnanceur à la perte d'un assistant.</span></p><h2><span>7. Sécurité</span></h2><p><span>Correction de vulnérabilités critiques CSRF et DNS rebinding.</span></p><p><span>Prévisualisation isolée des contenus actifs, permissions administrateur/opérateur renforcées, en-têtes HTTP protecteurs, sécurité de connexion et limites des requêtes.</span></p><p><span>Protection des fichiers web cachés, comparaison des clés API en temps constant et suppression des clés d'autorisation dans les URL de téléchargement des journaux.</span></p><p><span>Chiffrement de l'état AES-256-GCM avec dérivation HKDF-SHA256 et migration des anciennes données.</span></p><p><span>Signatures ECDSA P-256 liées aux sessions, protection contre le rejeu et modes désactivé, audit et vérification obligatoire pour les opérations compatibles.</span></p><p><span>Le chiffrement de l'état ne remplace pas le chiffrement complet du disque.</span></p><h2><span>8. Mises à jour plus sûres</span></h2><p><span>Signatures Ed25519, clés publiques de confiance configurables, signature hors ligne et contrôle SHA256.</span></p><p><span>Déploiement progressif de type canari, coordinateur en dernier, arrêt du déploiement en cas de défaillance.</span></p><p><span>Restauration automatique de l'exécutable précédent sur les plateformes compatibles.</span></p><p><span>La vérification Ed25519 obligatoire nécessite une clé de confiance et reste indépendante de la signature APK.</span></p><h2><span>9. Résilience et diagnostic</span></h2><p><span>50 scénarios de pannes simulées : coordinateur, réseau, moteur, configuration et téléchargements.</span></p><p><span>Amélioration de la réaffectation des tâches, de la récupération de configuration, de la synchronisation des sessions, de la reconnexion des appareils et de la validation des paramètres.</span></p><p><span>Journaux détaillés, masquage des secrets, téléchargements authentifiés et limites de taille.</span></p><p><span>Outils indépendants de comparaison de la télémétrie CPU et des résultats distribués avec llama.cpp autonome.</span></p><h2><span>10. Architecture et plateformes</span></h2><p><span>Versionnement des données, migrations automatiques, sauvegardes de configuration, migration portable et séparation du HTML, JavaScript et des composants de travail.</span></p><p><span>CI Go 1.26, documentation enrichie, tests de régression et analyses de sécurité.</span></p><p><span>Compilations réussies pour Windows x64, x86 et ARM64, Android et Linux. La version minimale de macOS passe à 12.</span></p><h2><span>11. Validation</span></h2><ul><li><p><span>Analyse Go, régression et détection de concurrence : réussite.</span></p></li><li><p><span>50 scénarios de pannes simulées : réussite.</span></p></li><li><p><span>Test de charge RPC : 4 000/4 000.</span></p></li><li><p><span>Ordonnancement de 10 et 100 nœuds logiques : réussite.</span></p></li><li><p><span>RPC avec 10 nœuds : 35/35.</span></p></li><li><p><span>RPC avec 100 nœuds : 395/395.</span></p></li><li><p><span>Panne et reconnexion des assistants : réussite.</span></p></li><li><p><span>Interface avec 1 000 appareils simulés : réussite.</span></p></li><li><p><span>jsdom, Playwright, sécurité CI et publication : réussite.</span></p></li></ul><p><span>Les tests RPC utilisent de vrais processus et des connexions TLS locales. Le test de 1 000 appareils concerne des données d'interface simulées, et non un cluster physique.</span></p><p><span>Les performances réelles de l'inférence distribuée restent à valider séparément.</span></p><h2><span>12. Feuille de route</span></h2><p><span>Migration du client Windows vers une version .NET maintenue, tests sur des appareils physiques, validation indépendante de l'inférence, optimisation des performances et de la sécurité.</span></p><p><span>Sauvegardez la configuration et mettez les appareils à jour progressivement.</span></p><p><span>&lt;/details&gt;</span></p><div><hr></div><p><span>&lt;details&gt;
&lt;summary&gt;🇺🇦 Українська — Що нового&lt;/summary&gt;</span></p><h1><span>I am THE SWARM 0.7.1 — Стабільний випуск</span></h1><p><strong><span>15 грудня 2026 року | Build 62</span></strong></p><p><span>Порівняно з попереднім стабільним випуском Build 50: 52 коміти, 165 змінених файлів, 20 400 доданих і 5 509 видалених рядків.</span></p><h2><span>1. Інтерфейс і робочий простір ШІ</span></h2><ul><li><p><span>Новий робочий простір і вдосконалена бічна панель.</span></p></li><li><p><span>Керування проєктами, документами та режимами роботи ШІ.</span></p></li><li><p><span>Розширена історія розмов.</span></p></li><li><p><span>Автоматичне відновлення позиції прокручування.</span></p></li><li><p><span>Відновлення розмов без повторного надсилання запитів.</span></p></li><li><p><span>Поступове оновлення відповідей і прогресу завдань.</span></p></li><li><p><span>Збереження стану форм, виділення та розгорнутих елементів.</span></p></li><li><p><span>Покращена обробка повідомлень із зображеннями.</span></p></li><li><p><span>Адаптивний мобільний інтерфейс, навігація та перенесення довгого тексту.</span></p></li><li><p><span>Додаткові підтвердження видалення й ефективніше відображення інтерфейсу.</span></p></li></ul><h2><span>2. Багатомовність</span></h2><p><span>Оновлено переклади інтерфейсу, діагностичних повідомлень, інструменти вилучення тексту та історію змін.</span></p><p><span>Сім мов: польська, англійська, китайська, гінді, іспанська, французька та українська.</span></p><h2><span>3. Керування пристроями та моніторинг CPU</span></h2><p><span>Покращена панель обчислювальної потужності, фільтрування, видалення відключених пристроїв і перемикання між пристроями.</span></p><p><span>Розмежування запланованого розподілу моделі та фактично завантажених частин.</span></p><p><span>Окремі показники CPU пристрою, вимірюваних процесів SWARM і SWARM Core.</span></p><p><span>Android використовує доступні системні лічильники або вимірювання процесів застосунку. Відсутність даних не відображається як нуль.</span></p><p><span>Налаштовуваний тест CPU: кількість потоків, навантаження, тривалість і скасування без зміни базового калібрування продуктивності.</span></p><h2><span>4. Моделі ШІ, завантаження та LoRA</span></h2><ul><li><p><span>Сканування локальної бібліотеки й реєстрація моделей без копіювання.</span></p></li><li><p><span>Імпорт із перевіркою SHA256.</span></p></li><li><p><span>Багатофайлові моделі GGUF і виявлення змін вихідних файлів.</span></p></li><li><p><span>Покращена синхронізація та захист від випадкового видалення.</span></p></li><li><p><span>Очищення, автоматичне приховування, скасування та відновлення завантажень.</span></p></li><li><p><span>Запобігання одночасному повторному завантаженню файлів.</span></p></li><li><p><span>Розпізнавання метаданих GGUF і адаптерів LoRA.</span></p></li><li><p><span>Пошук локальних адаптерів і потенційно сумісних базових моделей.</span></p></li><li><p><span>Спільний монітор завантажень.</span></p></li></ul><p><span>Перевірка метаданих допомагає виявляти несумісність, але не гарантує повної сумісності ваг моделі.</span></p><h2><span>5. Розподілені обчислення та пам'ять</span></h2><p><span>П'ять режимів: автоматичний, продуктивний, збалансований, економний і ручний.</span></p><p><span>Планувальник враховує продуктивність пристроїв, пропускну здатність пам'яті, навантаження, мережеві витрати та виміряну продуктивність завершених завдань на окремих пристроях.</span></p><p><span>Динамічний розподіл даних моделі з урахуванням обмежень пам'яті. Локальні обчислення можуть мати пріоритет, якщо мережеві витрати перевищують переваги розподілення.</span></p><p><span>Окреме відображення фізичної пам'яті, доступної пам'яті та бюджету SWARM. Захист зайнятих RPC-помічників від конфліктних завдань.</span></p><h2><span>6. Стабільність RPC/TLS</span></h2><p><span>Покращені зашифровані тунелі, закриття з'єднань, обробка помилок портів, ідентифікація помічників, виявлення відмов і повторне підключення.</span></p><p><span>Планувальник краще реагує на втрату допоміжних вузлів.</span></p><h2><span>7. Безпека</span></h2><p><span>Виправлено критичні вразливості CSRF і DNS rebinding.</span></p><p><span>Ізольований перегляд активного вмісту, посилені права адміністраторів та операторів, захисні HTTP-заголовки, захист входу й обмеження запитів.</span></p><p><span>Захист прихованих файлів вебсайтів, порівняння API-ключів за сталий час і видалення ключів авторизації з URL завантаження журналів.</span></p><p><span>Шифрування стану AES-256-GCM із HKDF-SHA256 та міграцією попередніх даних.</span></p><p><span>Підписи ECDSA P-256, прив'язані до сеансів, захист від повторення запитів і режими вимкнення, аудиту та обов'язкової перевірки підтримуваних операцій.</span></p><p><span>Шифрування стану не замінює повне шифрування диска.</span></p><h2><span>8. Безпечніші оновлення</span></h2><p><span>Підписи Ed25519, налаштовувані довірені відкриті ключі, офлайн-підписування та перевірка SHA256.</span></p><p><span>Поетапне оновлення за принципом canary deployment. Координатор оновлюється останнім, а в разі відмови пристрою подальше розгортання зупиняється.</span></p><p><span>Автоматичне відновлення попереднього виконуваного файлу на підтримуваних платформах.</span></p><p><span>Обов'язкова перевірка Ed25519 потребує налаштування довіреного ключа та не залежить від підписування APK.</span></p><h2><span>9. Стійкість до відмов і діагностика</span></h2><p><span>50 змодельованих сценаріїв відмов координатора, мережі, рушія, конфігурації та завантажень.</span></p><p><span>Покращено перепризначення завдань, відновлення конфігурації, синхронізацію сеансів, повторне приєднання пристроїв і перевірку налаштувань.</span></p><p><span>Розширені журнали, приховування секретів, авторизоване завантаження та обмеження розміру.</span></p><p><span>Незалежні інструменти порівняння телеметрії CPU та результатів розподілених обчислень з окремим llama.cpp.</span></p><h2><span>10. Архітектура та платформи</span></h2><p><span>Версіонування форматів даних, автоматичні міграції, резервні копії конфігурації, перенесення даних у портативний режим і розділення HTML, JavaScript та компонентів робочого простору.</span></p><p><span>CI на Go 1.26, розширена документація, регресійні тести й сканування безпеки.</span></p><p><span>Успішне збирання Windows x64, x86, ARM64, Android і Linux. Мінімальна версія macOS — 12.</span></p><h2><span>11. Результати тестів</span></h2><ul><li><p><span>Статичний аналіз Go, регресійні тести й виявлення гонок даних: успішно.</span></p></li><li><p><span>50 змодельованих сценаріїв відмов: успішно.</span></p></li><li><p><span>Стрес-тест RPC: 4 000/4 000.</span></p></li><li><p><span>Планування 10 і 100 логічних вузлів: успішно.</span></p></li><li><p><span>RPC із 10 вузлами: 35/35.</span></p></li><li><p><span>RPC зі 100 вузлами: 395/395.</span></p></li><li><p><span>Відмова й повторне підключення помічників: успішно.</span></p></li><li><p><span>Інтерфейс із 1 000 змодельованих пристроїв: успішно.</span></p></li><li><p><span>jsdom, Playwright, сканування безпеки CI та публікація: успішно.</span></p></li></ul><p><span>RPC-тести використовують реальні процеси з локальними TLS-з'єднаннями. Тест 1 000 пристроїв перевіряє інтерфейс на змодельованих даних, а не фізичний кластер.</span></p><p><span>Продуктивність реального розподіленого інференсу потребує окремої перевірки.</span></p><h2><span>12. Подальший розвиток</span></h2><p><span>Міграція Windows-клієнта на підтримувану версію .NET, тестування фізичних кластерів, незалежна перевірка інференсу, покращення продуктивності та безпеки.</span></p><p><span>Перед оновленням створіть резервну копію конфігурації та оновлюйте пристрої поетапно.</span></p><p><span>&lt;/details&gt;</span></p><div><hr></div><p><strong><span>One swarm. Many devices. Shared intelligence.</span></strong></p><h1><span>I am THE SWARM</span></h1>

# 🐝 I am THE SWARM 0.7.1 — STABLE

**15.12.2026 | Build 62 | Stable Release**

**🇵🇱 Polski · 🇬🇧 English · 🇨🇳 中文 · 🇮🇳 हिन्दी · 🇪🇸 Español · 🇫🇷 Français · 🇺🇦 Українська**

Nowe wydanie stabilne wprowadza rozbudowany interfejs użytkownika, nowoczesny obszar pracy z AI, inteligentne zarządzanie rozproszoną mocą obliczeniową oraz znaczące usprawnienia bezpieczeństwa i stabilności całego roju.

Wszystkie przedstawione zmiany dotyczą okresu od poprzedniego wydania stabilnego — build 50 z 10 grudnia 2026 r.

| Statystyki wydania | Wartość |
|---|---:|
| Nowe commity | 52 |
| Zmienione pliki | 165 |
| Dodane wiersze | 20 400 |
| Usunięte wiersze | 5 509 |
| Obsługiwane języki | 7 |

# 🇵🇱 Polski

## 🖥️ 1. Nowy interfejs użytkownika

Interfejs SWARM został znacząco rozbudowany, aby zapewnić wygodniejszą pracę z lokalną i rozproszoną sztuczną inteligencją.

- Nowy obszar pracy z AI.
- Rozbudowany panel boczny.
- Zarządzanie projektami i dokumentami.
- Usprawnione tryby pracy z AI.
- Rozszerzona historia rozmów.
- Automatyczne przywracanie pozycji przewijania.
- Odzyskiwanie rozmowy bez ponownego wysyłania zapytania.
- Przyrostowe wyświetlanie odpowiedzi i postępu zadań.
- Zachowanie stanu formularzy, zaznaczeń i rozwiniętych elementów podczas odświeżania.
- Ulepszona obsługa wiadomości zawierających obrazy.
- Poprawione skalowanie interfejsu na telefonach i małych ekranach.
- Czytelniejsza nawigacja.
- Poprawione zawijanie długich opisów.
- Dodatkowe potwierdzenia operacji usuwania.
- Optymalizacja aktualizowania elementów interfejsu bez niepotrzebnego przebudowywania całego widoku.

## 🌍 2. Wielojęzyczność

Rozszerzono i zaktualizowano tłumaczenia interfejsu, nowych funkcji, komunikatów oraz elementów diagnostycznych.

Obsługiwane języki:

- 🇵🇱 Polski
- 🇬🇧 Angielski
- 🇨🇳 Chiński
- 🇮🇳 Hindi
- 🇪🇸 Hiszpański
- 🇫🇷 Francuski
- 🇺🇦 Ukraiński

Zaktualizowano katalogi tłumaczeń, narzędzia wydobywania tekstów z kodu oraz wielojęzyczną historię zmian.

## 💻 3. Zarządzanie urządzeniami

- Rozbudowany panel mocy obliczeniowej.
- Czytelniejszy podgląd zasobów wszystkich urządzeń roju.
- Filtrowanie urządzeń według stanu połączenia, obciążenia i dostępności pomiarów.
- Możliwość usuwania rozłączonych urządzeń.
- Poprawione przełączanie pomiędzy szczegółami urządzeń.
- Podgląd planowanego przydziału danych modelu i faktycznie załadowanych części.
- Usprawniona obsługa dużych flot urządzeń.
- Szczegółowy podgląd postępu aktualizacji całego roju.

Interfejs przeszedł test renderowania i obsługi 1000 symulowanych urządzeń.

## 📱 4. Monitorowanie CPU i testowanie wydajności

Rozbudowano telemetrię urządzeń Windows, Linux i Android.

| Wskaźnik | Znaczenie |
|---|---|
| CPU | Wykorzystanie procesora całego urządzenia |
| CPU SWARM | Wykorzystanie procesora przez mierzalne procesy SWARM, silnika AI i RPC |
| CPU SWARM Core | Wykorzystanie procesora przez rdzeń SWARM |

Brak dostępnych danych nie jest już przedstawiany jako zerowe wykorzystanie procesora.

Na Androidzie pomiar całkowitego CPU zależy od możliwości udostępnianych przez system. W przypadku niedostępności liczników SWARM wykorzystuje dostępne pomiary własnych procesów.

### Konfigurowalny test procesora

Dodano możliwość określania:

- liczby wątków,
- poziomu obciążenia,
- czasu wykonywania testu.

Test można anulować. Wykonuje on rzeczywiste operacje obliczeniowe i nie nadpisuje podstawowej kalibracji wydajności urządzenia.

## 📦 5. Zarządzanie modelami AI

- Rozbudowana lokalna biblioteka modeli.
- Skanowanie katalogów w poszukiwaniu istniejących modeli.
- Rejestrowanie modeli bez konieczności kopiowania danych.
- Import modeli do katalogu zarządzanego przez SWARM.
- Obsługa wieloczęściowych modeli GGUF.
- Weryfikacja integralności importowanych plików za pomocą SHA256.
- Wykrywanie zmian plików źródłowych podczas importowania.
- Oddzielenie modeli zewnętrznych od źródeł automatycznej replikacji.
- Usprawnienia synchronizacji modeli.
- Dodatkowe zabezpieczenia przed przypadkowym usuwaniem danych.

### Zarządzanie pobieraniem

- Rozbudowana lista pobrań.
- Usuwanie pojedynczych zakończonych wpisów.
- Czyszczenie zakończonych operacji.
- Rozróżnienie usunięcia wpisu od usunięcia pobranego pliku.
- Konfigurowalne automatyczne ukrywanie zakończonych pobrań.
- Zachowywanie informacji o nieudanych operacjach.
- Usprawnione anulowanie i wznawianie pobierania.
- Zapobieganie równoczesnemu pobieraniu tego samego pliku.

## 🧬 6. Pamięć, uczenie i LoRA

- Rozszerzona obsługa metadanych GGUF.
- Rozpoznawanie adapterów LoRA.
- Wyszukiwanie lokalnych modeli i adapterów.
- Wyszukiwanie potencjalnie kompatybilnych modeli bazowych.
- Kontrola dostępnych parametrów zgodności modelu z adapterem.
- Wspólny monitor pobierania modeli i adapterów.
- Usprawnione zarządzanie funkcjami pamięci i uczenia.

Kontrola metadanych pomaga wykrywać niezgodności, ale nie gwarantuje pełnej zgodności wag modelu z adapterem.

## ⚡ 7. Inteligentna rozproszona moc obliczeniowa

Wprowadzono nową architekturę przydzielania zasobów obliczeniowych.

### Pięć trybów pracy

| Tryb | Przeznaczenie |
|---|---|
| Automatyczny | Samodzielny dobór zasobów przez rój |
| Wydajność | Priorytet szybkości obliczeń |
| Zrównoważony | Kompromis pomiędzy wydajnością a wykorzystaniem zasobów |
| Ekonomiczny | Preferowanie oszczędniejszej pracy |
| Ręczny | Samodzielne określanie udziału urządzeń w rozproszonych obliczeniach modelu |

### Nowy mechanizm harmonogramowania

- Uwzględnianie wydajności urządzeń.
- Uwzględnianie przepustowości pamięci.
- Uwzględnianie aktualnego obciążenia.
- Uwzględnianie kosztu komunikacji sieciowej.
- Wykorzystywanie wyników rzeczywistych, zakończonych zadań do szacowania wydajności poszczególnych urządzeń.
- Dynamiczne rozdzielanie danych modelu.
- Inteligentniejszy wybór pomiędzy obliczeniami lokalnymi a rozproszonymi.
- Zapobieganie przydzielaniu zajętych pomocników RPC do innych zadań.

Rój może zrezygnować z angażowania dodatkowych urządzeń, jeżeli koszt komunikacji byłby większy niż potencjalna korzyść wydajnościowa.

## 🧠 8. Zarządzanie pamięcią RAM całego roju

- Nowy mechanizm planowania pamięci modeli rozproszonych.
- Uwzględnianie indywidualnych ograniczeń RAM urządzeń.
- Redystrybucja danych pomiędzy dostępnymi urządzeniami.
- Uwzględnianie dodatkowego zapotrzebowania pamięci silnika.
- Rozróżnienie pamięci fizycznej, dostępnej pamięci i budżetu przydzielonego SWARM.
- Czytelniejszy podgląd zasobów całego klastra.
- Rozróżnienie planowanego i faktycznie załadowanego podziału danych modelu.

## 🔗 9. Stabilność komunikacji RPC/TLS

- Przebudowane mechanizmy komunikacji pomiędzy urządzeniami obliczeniowymi.
- Poprawione zarządzanie szyfrowanymi tunelami RPC.
- Poprawione zamykanie połączeń i zwalnianie zasobów.
- Lepsza obsługa zajętych portów oraz błędów uruchamiania serwerów.
- Wykrywanie utraty pomocników.
- Obsługa ponownego dołączania urządzeń po awarii.
- Identyfikowanie pomocników na podstawie tożsamości urządzenia, a nie wyłącznie adresu sieciowego.
- Zwiększona odporność na błędy współbieżności.
- Poprawione reagowanie harmonogramu na awarie połączeń.

## 🛡️ 10. Bezpieczeństwo

Przeprowadzono rozszerzony audyt bezpieczeństwa rdzenia i panelu [WWW](http://www/).

### Ochrona panelu i API

- Naprawiono krytyczne podatności CSRF i DNS rebinding.
- Ograniczono zaufanie do lokalnych połączeń administracyjnych.
- Zablokowano nieautoryzowane żądania pochodzące z innych stron internetowych.
- Wprowadzono izolację podglądu plików HTML, SVG i XML.
- Rozszerzono kontrolę uprawnień administratorów i operatorów.
- Zabezpieczono konfigurację programów i narzędzi zewnętrznych.
- Dodano ochronne nagłówki HTTP.
- Wprowadzono dodatkowe limity czasu i rozmiaru danych.
- Zabezpieczono dostęp do ukrytych plików hostowanych stron.
- Ulepszono mechanizmy logowania i ograniczania liczby nieudanych prób.
- Wprowadzono porównywanie kluczy API w stałym czasie.
- Usunięto klucze autoryzacyjne z adresów URL pobierania dzienników.

### Szyfrowanie danych

- AES-256-GCM do szyfrowania pliku stanu roju.
- HKDF-SHA256 do wyprowadzania klucza szyfrującego.
- Automatyczna migracja wcześniejszych, nieszyfrowanych plików stanu.
- Wykrywanie uszkodzenia lub nieautoryzowanej modyfikacji zaszyfrowanych danych.

### Podpisywanie operacji użytkowników

- Podpisy ECDSA P-256 powiązane z sesją użytkownika.
- Tymczasowe klucze przechowywane w pamięci przeglądarki.
- Weryfikacja integralności podpisanych operacji.
- Ochrona przed ponownym wykorzystaniem podpisanych żądań.
- Tryby wyłączenia, audytu i wymuszania podpisów dla obsługiwanych operacji.

Szyfrowanie stanu jest dodatkową warstwą ochrony, a nie zamiennikiem szyfrowania całego dysku lub sprzętowego magazynu kluczy.

## 🔐 11. Bezpieczniejsze aktualizacje

- Obsługa podpisów Ed25519 dla plików aktualizacji.
- Weryfikacja podpisów przed instalacją.
- Możliwość skonfigurowania własnego zaufanego klucza publicznego.
- Obsługa podpisywania wydań kluczem przechowywanym offline.
- Kontrola integralności SHA256.
- Etapowe aktualizacje metodą canary deployment.
- Aktualizowanie koordynatora na końcu kolejki.
- Zatrzymywanie aktualizacji po wykryciu nieprawidłowego działania urządzenia.
- Automatyczne przywracanie poprzedniego pliku wykonywalnego przy wykryciu pętli restartów na obsługiwanych platformach.
- Szczegółowe paski postępu aktualizacji.

Wymuszanie podpisów aktualizacji Ed25519 wymaga skonfigurowania zaufanego klucza publicznego. Mechanizm ten jest niezależny od podpisywania pakietów APK.

## 🔄 12. Odporność na awarie

Przeprowadzono 50 symulowanych scenariuszy awarii.

Wprowadzone poprawki obejmują:

- Odzyskiwanie po awarii koordynatora.
- Reagowanie na utratę połączenia i podział sieci.
- Ponowne przydzielanie zadań.
- Wykrywanie przerwanych i nieprawidłowych odpowiedzi silnika.
- Obsługę nieznanych modeli bez nieskończonego oczekiwania.
- Odzyskiwanie uszkodzonej konfiguracji z kopii zapasowej.
- Poprawioną synchronizację sesji użytkowników.
- Ponowne dołączanie urządzeń po utracie rejestracji.
- Walidację nieprawidłowych wartości ustawień.
- Zapobieganie wielokrotnemu pobieraniu tego samego pliku.

## 📊 13. Diagnostyka i dzienniki

- Rozszerzone poziomy szczegółowości logowania.
- Rejestrowanie wyników, czasu i rozmiaru operacji.
- Szczegółowe informacje diagnostyczne po awarii.
- Maskowanie sekretów w dziennikach.
- Rozbudowany podgląd logów urządzeń.
- Autoryzowane pobieranie dzienników.
- Kontrola rozmiaru pobieranych logów.
- Narzędzia do porównywania telemetrii SWARM z licznikami systemowymi.
- Narzędzia do niezależnego porównywania rozproszonych obliczeń z samodzielnym llama.cpp.

## 💾 14. Konfiguracja i architektura

- Wersjonowanie formatu konfiguracji i stanu roju.
- Automatyczne migracje danych pomiędzy wersjami.
- Kopie zapasowe konfiguracji.
- Lepsza obsługa uszkodzonych danych.
- Migracja danych aplikacji do lokalizacji przenośnej.
- Zachowanie istniejących ścieżek modeli, plików i wyników.
- Rozdzielenie kodu HTML, JavaScript i obszaru pracy.
- Rozbudowa dokumentacji technicznej.
- Aktualizacja środowiska CI do Go 1.26.
- Rozszerzenie automatycznych kontroli bezpieczeństwa i jakości.

## 🧪 15. Testy i skalowalność

| Test | Wynik |
|---|---|
| Analiza statyczna Go | ✅ PASS |
| Testy regresji | ✅ PASS |
| Detektor wyścigów danych | ✅ PASS |
| Symulacja 50 scenariuszy awarii | ✅ PASS |
| Stabilność tuneli RPC | ✅ 4000/4000 |
| Harmonogram 10 węzłów | ✅ PASS |
| Harmonogram 100 węzłów | ✅ PASS |
| RPC — 10 węzłów logicznych | ✅ 35/35 |
| RPC — 100 węzłów logicznych | ✅ 395/395 |
| Awaria procesu pomocniczego | ✅ PASS |
| Ponowne dołączenie pomocnika | ✅ PASS |
| Interfejs 1000 symulowanych urządzeń | ✅ PASS |
| Testy jsdom | ✅ PASS |
| Testy Playwright | ✅ PASS |
| Skan bezpieczeństwa CI | ✅ PASS |
| Budowanie i publikacja GitHub Actions | ✅ PASS |

Testy RPC wykorzystywały rzeczywiste procesy komunikujące się przez lokalne połączenia TLS. Test 1000 urządzeń obejmował interfejs pracujący na danych symulowanych.

Wyniki nie oznaczają przeprowadzenia testów na 1000 fizycznych urządzeń ani potwierdzenia wydajności rzeczywistej rozproszonej inferencji dużych modeli AI.

## 🌐 16. Platformy

Proces budowania GitHub Actions zakończył się pomyślnie dla wszystkich skonfigurowanych zadań wydania:

- Windows x64
- Windows x86
- Windows ARM64
- Android
- Linux

Minimalna wersja macOS została podniesiona do macOS 12.

## 🔮 17. Dalszy rozwój

- Migracja klienta Windows do najnowszej wspieranej wersji .NET.
- Testy fizycznych klastrów złożonych z komputerów i telefonów.
- Niezależna weryfikacja rzeczywistej rozproszonej inferencji AI.
- Dalsza optymalizacja komunikacji i wykorzystania zasobów.
- Dalszy rozwój mechanizmów bezpieczeństwa.

Przed aktualizacją zalecamy wykonanie kopii zapasowej konfiguracji i etapowe aktualizowanie urządzeń roju.

---

<details>
<summary>🇬🇧 English — What's new</summary>

# I am THE SWARM 0.7.1 — Stable Release

**December 15, 2026 | Build 62**

Compared with the previous stable release, build 50, this update introduces 52 commits affecting 165 files, with 20,400 lines added and 5,509 removed.

## 1. User interface and AI workspace

- Redesigned AI workspace and improved sidebar.
- Project and document management.
- Expanded AI working modes and conversation history.
- Automatic scroll-position restoration.
- Conversation recovery without resubmitting requests.
- Incremental response and task-progress updates.
- Preservation of form values, selections and expanded sections.
- Improved handling of image messages.
- Responsive mobile layout, navigation and long-text wrapping.
- Additional deletion confirmations.
- More efficient interface rendering.

## 2. Multilingual support

Updated interface translations, diagnostic messages, translation extraction tools and release histories.

Seven supported languages: Polish, English, Chinese, Hindi, Spanish, French and Ukrainian.

## 3. Device management and monitoring

Improved computing-power dashboard, device filtering, offline-device removal and device selection.

The interface distinguishes planned model allocation from loaded model partitions.

CPU monitoring now distinguishes whole-device CPU usage, measurable SWARM process usage and SWARM Core usage. Android uses available system counters or measurable application processes. Missing readings are not represented as zero.

A configurable CPU test supports thread count, workload, duration and cancellation without replacing the device's baseline calibration.

## 4. AI models, downloads and LoRA

- Local model-library scanning and registration without copying.
- Model importing with SHA256 integrity verification.
- Multipart GGUF support and source-change detection.
- Improved model synchronization and protection against accidental deletion.
- Download-list cleanup, automatic hiding, cancellation and resumption.
- Prevention of duplicate simultaneous downloads.
- GGUF metadata and LoRA adapter detection.
- Local adapter and potential base-model discovery.
- Shared download monitor for models and adapters.

Metadata checks help identify incompatibilities but do not guarantee full weight compatibility.

## 5. Distributed computing and memory

Five computing modes: automatic, performance, balanced, economy and manual.

The scheduler considers device performance, memory bandwidth, current load, network costs and measured performance from completed single-device jobs.

Model data is allocated dynamically within device memory limits. The swarm can prefer local execution when additional network communication would outweigh distributed-computing benefits.

Physical memory, available memory and SWARM memory budgets are displayed separately. Busy RPC helpers are protected against conflicting assignments.

## 6. RPC/TLS reliability

Improved encrypted tunnels, connection cleanup, port-error handling, helper identity verification, failure detection and reconnection.

The scheduler responds more reliably to unavailable helpers and conflicting assignments.

## 7. Security

Fixed critical CSRF and DNS rebinding vulnerabilities. Added isolated previews of active documents, stricter administrator/operator permissions, protective HTTP headers, login protections and request limits.

Hidden website files are protected. API keys are compared in constant time, and log-download URLs no longer carry authorization keys.

Swarm state supports AES-256-GCM encryption with HKDF-SHA256 key derivation and legacy-data migration.

Session-bound ECDSA P-256 action signatures support replay protection and configurable off, audit and enforcement modes for supported operations.

State encryption is an additional protection layer, not a replacement for full-disk encryption.

## 8. Safer updates

Ed25519 release-signature verification, configurable trusted public keys, offline signing support and SHA256 integrity checks.

Staged canary updates process the coordinator last and stop when an updated device becomes unhealthy.

Automatic executable rollback is available on supported platforms.

Ed25519 enforcement requires a configured trusted key and is separate from APK signing.

## 9. Resilience and diagnostics

Fifty simulated failure scenarios cover coordinator failures, network partitions, interrupted engine responses, configuration corruption and interrupted downloads.

Improved task reassignment, configuration recovery, session synchronization, device rejoining and settings validation.

Expanded diagnostic logging, secret masking and authenticated log downloads with size limits.

Added independent verification tools for CPU telemetry and distributed results against standalone llama.cpp.

## 10. Architecture and platforms

Versioned data formats, automatic migrations, configuration backups, portable data migration and separation of HTML, JavaScript and workspace components.

Expanded documentation, Go 1.26 CI, regression tests and security scanning.

Successful build jobs: Windows x64, x86 and ARM64, Android and Linux. The minimum macOS version is now 12.

## 11. Validation

- Go static analysis, regression tests and race detection: PASS.
- 50 simulated failure scenarios: PASS.
- RPC tunnel stress test: 4,000/4,000.
- Scheduling tests with 10 and 100 logical nodes: PASS.
- RPC with 10 logical nodes: 35/35 verified responses.
- RPC with 100 logical nodes: 395/395 verified responses.
- Helper failure and reconnection: PASS.
- UI with 1,000 simulated devices: PASS.
- jsdom, Playwright, CI security scanning and release workflow: PASS.

RPC tests use real processes over local TLS connections. The 1,000-device test validates simulated interface data, not a physical 1,000-device cluster.

Real distributed inference benchmarks remain a separate validation stage.

## 12. Roadmap

Migration of the Windows client to a supported .NET version, physical-device cluster testing, independent inference verification, and further performance and security improvements.

Back up your configuration and update swarm devices in stages.

</details>

---

<details>
<summary>🇨🇳 中文 — 更新内容</summary>

# I am THE SWARM 0.7.1 — 正式稳定版

**2026 年 12 月 15 日 | Build 62**

与上一稳定版本 Build 50 相比，本次更新包含 52 次提交、165 个变更文件，新增 20,400 行，删除 5,509 行。

## 1. 用户界面与 AI 工作区

- 全新的 AI 工作区和改进的侧边栏。
- 项目、文档及 AI 工作模式管理。
- 扩展对话历史记录。
- 自动恢复滚动位置，无需重新提交请求即可恢复对话。
- 增量显示回答和任务进度。
- 刷新时保留表单、选中状态和展开内容。
- 改进图片消息处理。
- 优化移动设备布局、导航及长文本换行。
- 增加删除确认，提升界面渲染效率。

## 2. 多语言支持

更新界面翻译、诊断消息、翻译提取工具及多语言更新日志。

支持波兰语、英语、中文、印地语、西班牙语、法语和乌克兰语。

## 3. 设备管理与性能监控

改进算力面板、设备筛选、离线设备移除及设备详情切换。

区分计划中的模型分配与实际加载的模型分片。

分别显示整台设备、可测量的 SWARM 进程以及 SWARM Core 的 CPU 使用率。Android 根据系统权限使用可用的系统计数器或应用进程数据。缺少数据时不再显示为零。

新增可配置的 CPU 测试，支持线程数、负载、持续时间及取消操作，不覆盖基础性能校准。

## 4. AI 模型、下载与 LoRA

- 扫描本地模型库，无需复制即可注册模型。
- 导入模型时使用 SHA256 校验完整性。
- 支持多文件 GGUF 模型及源文件变更检测。
- 改进模型同步和防误删除机制。
- 下载列表清理、自动隐藏、取消及恢复。
- 防止同时重复下载同一文件。
- GGUF 元数据及 LoRA 适配器识别。
- 搜索本地适配器和潜在兼容的基础模型。
- 模型与适配器共享下载监视器。

元数据检查有助于发现不兼容问题，但不能保证模型权重完全兼容。

## 5. 分布式计算与内存

提供自动、性能优先、均衡、节能和手动五种计算模式。

调度器综合考虑设备性能、内存带宽、当前负载、网络通信成本和单设备已完成任务的实测性能。

根据各设备的内存限制动态分配模型数据。当网络通信成本超过分布式计算收益时，可以优先选择本地计算。

分别显示物理内存、可用内存及 SWARM 内存预算，避免向繁忙的 RPC 节点分配冲突任务。

## 6. RPC/TLS 稳定性

改进加密通信隧道、连接释放、端口错误处理、辅助节点身份验证、故障检测和重新连接。

增强调度器对辅助节点失效的处理能力。

## 7. 安全性

修复严重的 CSRF 和 DNS 重绑定漏洞。

增加主动内容文件的隔离预览、管理员和操作员权限控制、HTTP 安全响应头、登录保护及请求限制。

保护托管网站隐藏文件，采用恒定时间 API 密钥比较，日志下载地址不再包含授权密钥。

使用 AES-256-GCM 和 HKDF-SHA256 保护蜂群状态，并支持旧数据迁移。

支持与会话绑定的 ECDSA P-256 操作签名、防重放机制以及关闭、审计和强制验证模式。

状态加密属于额外保护措施，不能替代全磁盘加密。

## 8. 更安全的更新

支持 Ed25519 更新签名、可信公钥配置、离线签名及 SHA256 完整性校验。

采用金丝雀式分阶段更新，协调节点最后更新。发现设备异常时停止后续更新。

在支持的平台上提供自动回滚。

强制 Ed25519 验证需要配置可信公钥，与 APK 签名机制相互独立。

## 9. 故障恢复与诊断

完成 50 种模拟故障场景测试，包括协调节点故障、网络分区、引擎响应中断、配置损坏和下载中断。

改进任务重新分配、配置恢复、会话同步、设备重新加入及设置验证。

扩展诊断日志、敏感信息遮蔽、授权日志下载和大小限制。

新增独立验证工具，用于比较 CPU 遥测数据及独立 llama.cpp 的计算结果。

## 10. 架构与平台

数据格式版本管理、自动迁移、配置备份、便携式数据迁移，以及 HTML、JavaScript 与工作区组件分离。

扩展技术文档、回归测试和安全扫描，CI 更新至 Go 1.26。

Windows x64、x86、ARM64、Android 和 Linux 构建任务均成功完成。macOS 最低版本提升至 12。

## 11. 测试结果

- Go 静态分析、回归测试和竞态检测：通过。
- 50 种模拟故障场景：通过。
- RPC 压力测试：4,000/4,000。
- 10 和 100 个逻辑节点调度测试：通过。
- 10 个逻辑节点 RPC：35/35。
- 100 个逻辑节点 RPC：395/395。
- 辅助节点故障和重新连接：通过。
- 1,000 个模拟设备界面测试：通过。
- jsdom、Playwright、CI 安全扫描和发布流程：通过。

RPC 测试使用真实进程和本地 TLS 连接。1,000 个设备测试仅验证模拟界面数据，并不代表实际连接了 1,000 台物理设备。

真实分布式大模型推理性能仍需独立验证。

## 12. 后续计划

将 Windows 客户端迁移至受支持的 .NET 版本，开展物理设备集群测试、独立推理验证，并进一步优化性能与安全性。

建议更新前备份配置，并分阶段更新设备。

</details>

---

<details>
<summary>🇮🇳 हिन्दी — नया क्या है</summary>

# I am THE SWARM 0.7.1 — स्थिर संस्करण

**15 दिसंबर 2026 | Build 62**

पिछले स्थिर संस्करण Build 50 की तुलना में 52 कमिट, 165 बदली हुई फ़ाइलें, 20,400 नई पंक्तियाँ और 5,509 हटाई गई पंक्तियाँ।

## 1. यूज़र इंटरफ़ेस और AI कार्यक्षेत्र

- नया AI कार्यक्षेत्र और बेहतर साइडबार।
- प्रोजेक्ट, दस्तावेज़ और AI कार्य मोड का प्रबंधन।
- विस्तृत बातचीत इतिहास।
- स्क्रॉल स्थिति की स्वतः बहाली।
- अनुरोध दोबारा भेजे बिना बातचीत की पुनर्प्राप्ति।
- उत्तरों और कार्य प्रगति का क्रमिक अपडेट।
- फ़ॉर्म, चयन और खुले अनुभागों की स्थिति सुरक्षित रखना।
- चित्र संदेशों का बेहतर प्रबंधन।
- मोबाइल लेआउट, नेविगेशन और लंबे पाठ का बेहतर प्रदर्शन।
- हटाने से पहले अतिरिक्त पुष्टि और अधिक कुशल रेंडरिंग।

## 2. बहुभाषी समर्थन

इंटरफ़ेस अनुवाद, डायग्नोस्टिक संदेश, अनुवाद उपकरण और बदलावों का इतिहास अपडेट किया गया।

सात भाषाएँ: पोलिश, अंग्रेज़ी, चीनी, हिन्दी, स्पेनिश, फ़्रेंच और यूक्रेनी।

## 3. डिवाइस प्रबंधन और CPU निगरानी

बेहतर कंप्यूटिंग डैशबोर्ड, डिवाइस फ़िल्टर, ऑफ़लाइन डिवाइस हटाने और डिवाइस विवरण बदलने की सुविधा।

मॉडल के नियोजित विभाजन और वास्तव में लोड हुए हिस्सों को अलग दिखाया जाता है।

पूरे डिवाइस, मापे जा सकने वाले SWARM प्रोसेस और SWARM Core के CPU उपयोग के अलग-अलग संकेतक।

Android उपलब्ध सिस्टम काउंटर या ऐप प्रोसेस के माप का उपयोग करता है। अनुपलब्ध डेटा को शून्य नहीं दिखाया जाता।

CPU परीक्षण में थ्रेड संख्या, लोड और अवधि चुन सकते हैं। परीक्षण रद्द किया जा सकता है और मूल प्रदर्शन कैलिब्रेशन नहीं बदलता।

## 4. AI मॉडल, डाउनलोड और LoRA

- स्थानीय मॉडल लाइब्रेरी स्कैन और बिना कॉपी किए मॉडल पंजीकरण।
- SHA256 अखंडता जाँच के साथ मॉडल आयात।
- बहु-फ़ाइल GGUF मॉडल और स्रोत फ़ाइल परिवर्तनों की पहचान।
- मॉडल सिंक्रोनाइज़ेशन और आकस्मिक हटाने से बेहतर सुरक्षा।
- डाउनलोड सूची की सफ़ाई, स्वतः छिपाना, रद्द करना और फिर शुरू करना।
- एक ही फ़ाइल के समानांतर दोहराए गए डाउनलोड की रोकथाम।
- GGUF मेटाडेटा और LoRA एडाप्टर पहचान।
- स्थानीय एडाप्टर और संभावित संगत बेस मॉडल की खोज।
- मॉडल और एडाप्टर के लिए साझा डाउनलोड मॉनिटर।

मेटाडेटा जाँच संभावित असंगतियाँ पहचानती है, लेकिन मॉडल वेट की पूर्ण संगतता की गारंटी नहीं देती।

## 5. वितरित कंप्यूटिंग और मेमोरी

पाँच मोड: स्वचालित, उच्च प्रदर्शन, संतुलित, किफ़ायती और मैनुअल।

शेड्यूलर डिवाइस प्रदर्शन, मेमोरी बैंडविड्थ, वर्तमान लोड, नेटवर्क लागत और सफल एकल-डिवाइस कार्यों के मापे गए प्रदर्शन को ध्यान में रखता है।

डिवाइस की मेमोरी सीमाओं के भीतर मॉडल डेटा का गतिशील आवंटन। नेटवर्क लागत अधिक होने पर स्थानीय कंप्यूटिंग को प्राथमिकता दी जा सकती है।

भौतिक RAM, उपलब्ध RAM और SWARM मेमोरी बजट अलग-अलग दिखाए जाते हैं। व्यस्त RPC सहायक को विरोधी कार्य आवंटन से बचाया जाता है।

## 6. RPC/TLS स्थिरता

एन्क्रिप्टेड टनल, कनेक्शन बंद करने, पोर्ट त्रुटियों, सहायक डिवाइस पहचान, विफलता पहचान और पुनः कनेक्शन में सुधार।

सहायक डिवाइस विफल होने पर शेड्यूलर बेहतर प्रतिक्रिया देता है।

## 7. सुरक्षा

गंभीर CSRF और DNS rebinding कमजोरियाँ ठीक की गईं।

सक्रिय सामग्री का पृथक पूर्वावलोकन, बेहतर एडमिन/ऑपरेटर अधिकार नियंत्रण, सुरक्षित HTTP हेडर, लॉगिन सुरक्षा और अनुरोध सीमाएँ।

छिपी वेबसाइट फ़ाइलों की सुरक्षा, स्थिर समय में API कुंजी तुलना और लॉग डाउनलोड URL से प्राधिकरण कुंजी हटाना।

AES-256-GCM और HKDF-SHA256 के साथ SWARM स्थिति का एन्क्रिप्शन तथा पुराने डेटा का माइग्रेशन।

सत्र से जुड़े ECDSA P-256 हस्ताक्षर, रीप्ले सुरक्षा और समर्थित कार्यों के लिए बंद, ऑडिट तथा अनिवार्य सत्यापन मोड।

स्थिति एन्क्रिप्शन अतिरिक्त सुरक्षा है, पूर्ण डिस्क एन्क्रिप्शन का विकल्प नहीं।

## 8. सुरक्षित अपडेट

Ed25519 हस्ताक्षर सत्यापन, विश्वसनीय सार्वजनिक कुंजी, ऑफ़लाइन हस्ताक्षर और SHA256 अखंडता जाँच।

चरणबद्ध कैनरी अपडेट में समन्वयक सबसे अंत में अपडेट होता है। किसी डिवाइस की विफलता पर आगे के अपडेट रुक जाते हैं।

समर्थित प्लेटफ़ॉर्म पर स्वचालित रोलबैक।

अनिवार्य Ed25519 सत्यापन के लिए विश्वसनीय कुंजी आवश्यक है। यह APK हस्ताक्षर से स्वतंत्र है।

## 9. विफलता से पुनर्प्राप्ति और डायग्नोस्टिक्स

50 सिम्युलेटेड विफलता परिदृश्यों का परीक्षण: समन्वयक, नेटवर्क, इंजन, कॉन्फ़िगरेशन और डाउनलोड विफलताएँ।

कार्य पुनः आवंटन, कॉन्फ़िगरेशन रिकवरी, सत्र सिंक्रोनाइज़ेशन, डिवाइस पुनः जुड़ने और सेटिंग सत्यापन में सुधार।

विस्तृत लॉग, गोपनीय जानकारी छिपाना, अधिकृत लॉग डाउनलोड और आकार सीमाएँ।

CPU टेलीमेट्री तथा स्वतंत्र llama.cpp परिणामों की तुलना के लिए नए सत्यापन उपकरण।

## 10. आर्किटेक्चर और प्लेटफ़ॉर्म

डेटा फ़ॉर्मेट वर्ज़निंग, स्वतः माइग्रेशन, कॉन्फ़िगरेशन बैकअप, पोर्टेबल डेटा माइग्रेशन और HTML/JavaScript कार्यक्षेत्र का पृथक्करण।

Go 1.26 CI, विस्तृत दस्तावेज़, रिग्रेशन टेस्ट और सुरक्षा स्कैन।

Windows x64, x86, ARM64, Android और Linux बिल्ड सफल। न्यूनतम macOS संस्करण अब 12 है।

## 11. परीक्षण परिणाम

- Go विश्लेषण, रिग्रेशन और रेस डिटेक्शन: सफल।
- 50 सिम्युलेटेड विफलताएँ: सफल।
- RPC परीक्षण: 4,000/4,000।
- 10 और 100 लॉजिकल नोड शेड्यूलिंग: सफल।
- 10 नोड RPC: 35/35।
- 100 नोड RPC: 395/395।
- सहायक विफलता और पुनः कनेक्शन: सफल।
- 1,000 सिम्युलेटेड डिवाइस इंटरफ़ेस: सफल।
- jsdom, Playwright, CI सुरक्षा स्कैन और रिलीज़ प्रक्रिया: सफल।

RPC परीक्षण वास्तविक प्रोसेस और स्थानीय TLS कनेक्शन पर आधारित हैं। 1,000 डिवाइस का परीक्षण सिम्युलेटेड इंटरफ़ेस का है, भौतिक क्लस्टर का नहीं।

वास्तविक वितरित AI इन्फ़रेंस का प्रदर्शन अलग से सत्यापित किया जाएगा।

## 12. आगे की योजना

Windows क्लाइंट को समर्थित .NET संस्करण पर माइग्रेट करना, भौतिक डिवाइस क्लस्टर परीक्षण, स्वतंत्र इन्फ़रेंस सत्यापन तथा प्रदर्शन और सुरक्षा में सुधार।

अपडेट से पहले कॉन्फ़िगरेशन का बैकअप लें और डिवाइस चरणबद्ध तरीके से अपडेट करें।

</details>

---

<details>
<summary>🇪🇸 Español — Novedades</summary>

# I am THE SWARM 0.7.1 — Versión estable

**15 de diciembre de 2026 | Build 62**

Respecto a la versión estable anterior, build 50: 52 commits, 165 archivos modificados, 20.400 líneas añadidas y 5.509 eliminadas.

## 1. Interfaz y espacio de trabajo con IA

Nuevo espacio de trabajo, barra lateral mejorada, gestión de proyectos y documentos, modos de trabajo y ampliación del historial de conversaciones.

Restauración de la posición de desplazamiento y recuperación de conversaciones sin reenviar solicitudes.

Actualización incremental de respuestas y progreso, conservación de formularios y secciones abiertas, mejor gestión de imágenes, diseño móvil, navegación y confirmaciones de eliminación.

## 2. Compatibilidad multilingüe

Traducciones de la interfaz, mensajes de diagnóstico, herramientas de extracción e historiales de cambios actualizados.

Siete idiomas: polaco, inglés, chino, hindi, español, francés y ucraniano.

## 3. Gestión de dispositivos y CPU

Panel de potencia de cálculo mejorado, filtros, eliminación de dispositivos desconectados y selección de dispositivos.

Distinción entre la distribución planificada del modelo y las partes realmente cargadas.

Medición independiente de CPU del dispositivo, procesos medibles de SWARM y SWARM Core.

Android utiliza los contadores disponibles o las mediciones de sus procesos. Los datos no disponibles no se muestran como cero.

Prueba configurable de CPU con número de hilos, carga, duración y cancelación, sin sustituir la calibración básica.

## 4. Modelos, descargas y LoRA

- Escaneo de la biblioteca local y registro sin copiar datos.
- Importación con verificación SHA256.
- Modelos GGUF de varias partes y detección de cambios en el origen.
- Mejor sincronización y protección contra eliminaciones accidentales.
- Limpieza, ocultación automática, cancelación y reanudación de descargas.
- Prevención de descargas simultáneas duplicadas.
- Reconocimiento de metadatos GGUF y adaptadores LoRA.
- Búsqueda local de adaptadores y posibles modelos base compatibles.
- Monitor compartido de descargas.

Los metadatos permiten detectar incompatibilidades, pero no garantizan la compatibilidad completa de los pesos.

## 5. Computación distribuida y memoria

Cinco modos: automático, rendimiento, equilibrado, económico y manual.

El planificador considera rendimiento, ancho de banda de memoria, carga, coste de red y mediciones de tareas completadas en dispositivos individuales.

Distribución dinámica de los datos del modelo dentro de los límites de memoria. Se puede preferir la ejecución local cuando la comunicación distribuida resulte más costosa.

Memoria física, disponible y presupuesto SWARM diferenciados. Protección de auxiliares RPC ocupados frente a asignaciones incompatibles.

## 6. Estabilidad RPC/TLS

Mejoras en túneles cifrados, cierre de conexiones, errores de puertos, identidad de auxiliares, detección de fallos y reconexión.

El planificador responde mejor a la pérdida de auxiliares.

## 7. Seguridad

Corrección de vulnerabilidades críticas CSRF y DNS rebinding.

Previsualización aislada de contenido activo, permisos de administrador y operador más estrictos, cabeceras HTTP protectoras, seguridad de inicio de sesión y límites de solicitudes.

Protección de archivos web ocultos, comparación de claves API en tiempo constante y eliminación de claves de autorización de las URL de descarga de registros.

Cifrado del estado con AES-256-GCM y HKDF-SHA256, con migración de datos anteriores.

Firmas ECDSA P-256 vinculadas a la sesión, protección contra repetición y modos desactivado, auditoría y aplicación obligatoria para operaciones compatibles.

El cifrado del estado no sustituye al cifrado completo del disco.

## 8. Actualizaciones más seguras

Firmas Ed25519, claves públicas de confianza configurables, firma sin conexión y comprobación SHA256.

Actualizaciones por fases mediante canary deployment, con el coordinador al final. El despliegue se detiene si un dispositivo actualizado falla.

Restauración automática del ejecutable anterior en plataformas compatibles.

La verificación obligatoria Ed25519 requiere configurar una clave de confianza y es independiente de la firma APK.

## 9. Resiliencia y diagnóstico

50 escenarios de fallos simulados: coordinador, red, motor, configuración y descargas.

Mejor reasignación de tareas, recuperación de configuraciones, sincronización de sesiones, reincorporación de dispositivos y validación de ajustes.

Registros ampliados, ocultación de secretos, descargas autenticadas y límites de tamaño.

Herramientas independientes para comparar la telemetría CPU y los resultados distribuidos con llama.cpp independiente.

## 10. Arquitectura y plataformas

Versionado de datos, migraciones automáticas, copias de configuración, migración portátil y separación de HTML, JavaScript y espacio de trabajo.

CI con Go 1.26, documentación ampliada, pruebas de regresión y análisis de seguridad.

Compilaciones correctas para Windows x64, x86 y ARM64, Android y Linux. La versión mínima de macOS pasa a ser 12.

## 11. Pruebas

- Análisis Go, regresión y detector de carreras: correctos.
- 50 escenarios simulados de fallos: correctos.
- Estrés RPC: 4.000/4.000.
- Planificación de 10 y 100 nodos lógicos: correcta.
- RPC con 10 nodos: 35/35.
- RPC con 100 nodos: 395/395.
- Fallo y reincorporación de auxiliares: correctos.
- Interfaz con 1.000 dispositivos simulados: correcta.
- jsdom, Playwright, análisis de seguridad CI y publicación: correctos.

Las pruebas RPC utilizan procesos reales con TLS local. La prueba de 1.000 dispositivos valida la interfaz con datos simulados, no un clúster físico.

El rendimiento de la inferencia distribuida real requiere una validación independiente.

## 12. Próximos pasos

Migración del cliente Windows a una versión compatible de .NET, pruebas con dispositivos físicos, verificación independiente de inferencia y mejoras de rendimiento y seguridad.

Realice una copia de la configuración y actualice los dispositivos por fases.

</details>

---

<details>
<summary>🇫🇷 Français — Nouveautés</summary>

# I am THE SWARM 0.7.1 — Version stable

**15 décembre 2026 | Build 62**

Par rapport à la version stable précédente, build 50 : 52 commits, 165 fichiers modifiés, 20 400 lignes ajoutées et 5 509 supprimées.

## 1. Interface et espace de travail IA

Nouvel espace de travail, barre latérale améliorée, gestion des projets et documents, modes de travail IA et historique enrichi.

Restauration du défilement et récupération des conversations sans renvoyer les requêtes.

Mises à jour progressives des réponses et tâches, conservation des formulaires et sections ouvertes, meilleure gestion des images, affichage mobile, navigation et confirmations de suppression.

## 2. Prise en charge multilingue

Mise à jour des traductions, messages de diagnostic, outils d'extraction et historiques des modifications.

Sept langues : polonais, anglais, chinois, hindi, espagnol, français et ukrainien.

## 3. Gestion des appareils et surveillance CPU

Tableau de puissance de calcul amélioré, filtrage, suppression des appareils hors ligne et sélection des appareils.

Distinction entre la répartition prévue et les parties réellement chargées du modèle.

Mesures distinctes du CPU global, des processus SWARM mesurables et de SWARM Core.

Android utilise les compteurs disponibles ou les mesures des processus applicatifs. Une mesure indisponible n'est pas affichée comme zéro.

Test CPU configurable : threads, charge, durée et annulation, sans remplacer la calibration de référence.

## 4. Modèles, téléchargements et LoRA

- Analyse de la bibliothèque locale et enregistrement sans copie.
- Importation avec contrôle SHA256.
- GGUF multifichiers et détection des modifications à la source.
- Synchronisation améliorée et protection contre les suppressions accidentelles.
- Nettoyage, masquage automatique, annulation et reprise des téléchargements.
- Prévention des téléchargements simultanés en double.
- Détection des métadonnées GGUF et adaptateurs LoRA.
- Recherche locale d'adaptateurs et de modèles de base potentiellement compatibles.
- Moniteur de téléchargement partagé.

La vérification des métadonnées aide à détecter les incompatibilités, sans garantir la compatibilité complète des poids.

## 5. Calcul distribué et mémoire

Cinq modes : automatique, performance, équilibré, économique et manuel.

L'ordonnanceur tient compte des performances, de la bande passante mémoire, de la charge, du coût réseau et des performances mesurées sur les tâches terminées par un seul appareil.

Répartition dynamique des données du modèle selon les limites mémoire. Le calcul local peut être privilégié lorsque le coût réseau dépasse les avantages de la distribution.

Distinction entre mémoire physique, disponible et budget SWARM. Protection des assistants RPC occupés contre les affectations incompatibles.

## 6. Stabilité RPC/TLS

Amélioration des tunnels chiffrés, de la fermeture des connexions, des erreurs de ports, de l'identification des assistants, de la détection des pannes et de la reconnexion.

Meilleure réaction de l'ordonnanceur à la perte d'un assistant.

## 7. Sécurité

Correction de vulnérabilités critiques CSRF et DNS rebinding.

Prévisualisation isolée des contenus actifs, permissions administrateur/opérateur renforcées, en-têtes HTTP protecteurs, sécurité de connexion et limites des requêtes.

Protection des fichiers web cachés, comparaison des clés API en temps constant et suppression des clés d'autorisation dans les URL de téléchargement des journaux.

Chiffrement de l'état AES-256-GCM avec dérivation HKDF-SHA256 et migration des anciennes données.

Signatures ECDSA P-256 liées aux sessions, protection contre le rejeu et modes désactivé, audit et vérification obligatoire pour les opérations compatibles.

Le chiffrement de l'état ne remplace pas le chiffrement complet du disque.

## 8. Mises à jour plus sûres

Signatures Ed25519, clés publiques de confiance configurables, signature hors ligne et contrôle SHA256.

Déploiement progressif de type canari, coordinateur en dernier, arrêt du déploiement en cas de défaillance.

Restauration automatique de l'exécutable précédent sur les plateformes compatibles.

La vérification Ed25519 obligatoire nécessite une clé de confiance et reste indépendante de la signature APK.

## 9. Résilience et diagnostic

50 scénarios de pannes simulées : coordinateur, réseau, moteur, configuration et téléchargements.

Amélioration de la réaffectation des tâches, de la récupération de configuration, de la synchronisation des sessions, de la reconnexion des appareils et de la validation des paramètres.

Journaux détaillés, masquage des secrets, téléchargements authentifiés et limites de taille.

Outils indépendants de comparaison de la télémétrie CPU et des résultats distribués avec llama.cpp autonome.

## 10. Architecture et plateformes

Versionnement des données, migrations automatiques, sauvegardes de configuration, migration portable et séparation du HTML, JavaScript et des composants de travail.

CI Go 1.26, documentation enrichie, tests de régression et analyses de sécurité.

Compilations réussies pour Windows x64, x86 et ARM64, Android et Linux. La version minimale de macOS passe à 12.

## 11. Validation

- Analyse Go, régression et détection de concurrence : réussite.
- 50 scénarios de pannes simulées : réussite.
- Test de charge RPC : 4 000/4 000.
- Ordonnancement de 10 et 100 nœuds logiques : réussite.
- RPC avec 10 nœuds : 35/35.
- RPC avec 100 nœuds : 395/395.
- Panne et reconnexion des assistants : réussite.
- Interface avec 1 000 appareils simulés : réussite.
- jsdom, Playwright, sécurité CI et publication : réussite.

Les tests RPC utilisent de vrais processus et des connexions TLS locales. Le test de 1 000 appareils concerne des données d'interface simulées, et non un cluster physique.

Les performances réelles de l'inférence distribuée restent à valider séparément.

## 12. Feuille de route

Migration du client Windows vers une version .NET maintenue, tests sur des appareils physiques, validation indépendante de l'inférence, optimisation des performances et de la sécurité.

Sauvegardez la configuration et mettez les appareils à jour progressivement.

</details>

---

<details>
<summary>🇺🇦 Українська — Що нового</summary>

# I am THE SWARM 0.7.1 — Стабільний випуск

**15 грудня 2026 року | Build 62**

Порівняно з попереднім стабільним випуском Build 50: 52 коміти, 165 змінених файлів, 20 400 доданих і 5 509 видалених рядків.

## 1. Інтерфейс і робочий простір ШІ

- Новий робочий простір і вдосконалена бічна панель.
- Керування проєктами, документами та режимами роботи ШІ.
- Розширена історія розмов.
- Автоматичне відновлення позиції прокручування.
- Відновлення розмов без повторного надсилання запитів.
- Поступове оновлення відповідей і прогресу завдань.
- Збереження стану форм, виділення та розгорнутих елементів.
- Покращена обробка повідомлень із зображеннями.
- Адаптивний мобільний інтерфейс, навігація та перенесення довгого тексту.
- Додаткові підтвердження видалення й ефективніше відображення інтерфейсу.

## 2. Багатомовність

Оновлено переклади інтерфейсу, діагностичних повідомлень, інструменти вилучення тексту та історію змін.

Сім мов: польська, англійська, китайська, гінді, іспанська, французька та українська.

## 3. Керування пристроями та моніторинг CPU

Покращена панель обчислювальної потужності, фільтрування, видалення відключених пристроїв і перемикання між пристроями.

Розмежування запланованого розподілу моделі та фактично завантажених частин.

Окремі показники CPU пристрою, вимірюваних процесів SWARM і SWARM Core.

Android використовує доступні системні лічильники або вимірювання процесів застосунку. Відсутність даних не відображається як нуль.

Налаштовуваний тест CPU: кількість потоків, навантаження, тривалість і скасування без зміни базового калібрування продуктивності.

## 4. Моделі ШІ, завантаження та LoRA

- Сканування локальної бібліотеки й реєстрація моделей без копіювання.
- Імпорт із перевіркою SHA256.
- Багатофайлові моделі GGUF і виявлення змін вихідних файлів.
- Покращена синхронізація та захист від випадкового видалення.
- Очищення, автоматичне приховування, скасування та відновлення завантажень.
- Запобігання одночасному повторному завантаженню файлів.
- Розпізнавання метаданих GGUF і адаптерів LoRA.
- Пошук локальних адаптерів і потенційно сумісних базових моделей.
- Спільний монітор завантажень.

Перевірка метаданих допомагає виявляти несумісність, але не гарантує повної сумісності ваг моделі.

## 5. Розподілені обчислення та пам'ять

П'ять режимів: автоматичний, продуктивний, збалансований, економний і ручний.

Планувальник враховує продуктивність пристроїв, пропускну здатність пам'яті, навантаження, мережеві витрати та виміряну продуктивність завершених завдань на окремих пристроях.

Динамічний розподіл даних моделі з урахуванням обмежень пам'яті. Локальні обчислення можуть мати пріоритет, якщо мережеві витрати перевищують переваги розподілення.

Окреме відображення фізичної пам'яті, доступної пам'яті та бюджету SWARM. Захист зайнятих RPC-помічників від конфліктних завдань.

## 6. Стабільність RPC/TLS

Покращені зашифровані тунелі, закриття з'єднань, обробка помилок портів, ідентифікація помічників, виявлення відмов і повторне підключення.

Планувальник краще реагує на втрату допоміжних вузлів.

## 7. Безпека

Виправлено критичні вразливості CSRF і DNS rebinding.

Ізольований перегляд активного вмісту, посилені права адміністраторів та операторів, захисні HTTP-заголовки, захист входу й обмеження запитів.

Захист прихованих файлів вебсайтів, порівняння API-ключів за сталий час і видалення ключів авторизації з URL завантаження журналів.

Шифрування стану AES-256-GCM із HKDF-SHA256 та міграцією попередніх даних.

Підписи ECDSA P-256, прив'язані до сеансів, захист від повторення запитів і режими вимкнення, аудиту та обов'язкової перевірки підтримуваних операцій.

Шифрування стану не замінює повне шифрування диска.

## 8. Безпечніші оновлення

Підписи Ed25519, налаштовувані довірені відкриті ключі, офлайн-підписування та перевірка SHA256.

Поетапне оновлення за принципом canary deployment. Координатор оновлюється останнім, а в разі відмови пристрою подальше розгортання зупиняється.

Автоматичне відновлення попереднього виконуваного файлу на підтримуваних платформах.

Обов'язкова перевірка Ed25519 потребує налаштування довіреного ключа та не залежить від підписування APK.

## 9. Стійкість до відмов і діагностика

50 змодельованих сценаріїв відмов координатора, мережі, рушія, конфігурації та завантажень.

Покращено перепризначення завдань, відновлення конфігурації, синхронізацію сеансів, повторне приєднання пристроїв і перевірку налаштувань.

Розширені журнали, приховування секретів, авторизоване завантаження та обмеження розміру.

Незалежні інструменти порівняння телеметрії CPU та результатів розподілених обчислень з окремим llama.cpp.

## 10. Архітектура та платформи

Версіонування форматів даних, автоматичні міграції, резервні копії конфігурації, перенесення даних у портативний режим і розділення HTML, JavaScript та компонентів робочого простору.

CI на Go 1.26, розширена документація, регресійні тести й сканування безпеки.

Успішне збирання Windows x64, x86, ARM64, Android і Linux. Мінімальна версія macOS — 12.

## 11. Результати тестів

- Статичний аналіз Go, регресійні тести й виявлення гонок даних: успішно.
- 50 змодельованих сценаріїв відмов: успішно.
- Стрес-тест RPC: 4 000/4 000.
- Планування 10 і 100 логічних вузлів: успішно.
- RPC із 10 вузлами: 35/35.
- RPC зі 100 вузлами: 395/395.
- Відмова й повторне підключення помічників: успішно.
- Інтерфейс із 1 000 змодельованих пристроїв: успішно.
- jsdom, Playwright, сканування безпеки CI та публікація: успішно.

RPC-тести використовують реальні процеси з локальними TLS-з'єднаннями. Тест 1 000 пристроїв перевіряє інтерфейс на змодельованих даних, а не фізичний кластер.

Продуктивність реального розподіленого інференсу потребує окремої перевірки.

## 12. Подальший розвиток

Міграція Windows-клієнта на підтримувану версію .NET, тестування фізичних кластерів, незалежна перевірка інференсу, покращення продуктивності та безпеки.

Перед оновленням створіть резервну копію конфігурації та оновлюйте пристрої поетапно.

</details>

---

**One swarm. Many devices. Shared intelligence.**

# I am THE SWARM

---

## Wydanie v0.7.1-beta.59

- Tytuł: I am THE SWARM v0.7.1 beta 59
- Opublikowano: 2026-12-14T02:42:57Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-10 – Jakość, aktualizacje, dziennik (przegląd seniora)
- **Testy pilnują wydań:** CI uruchamia `go vet` i testy (z wykrywaniem wyścigów) przed budowaniem – zepsuty test nie trafi już na urządzenia. Doszedł też skan bezpieczeństwa (govulncheck, staticcheck, gosec).
- **Bezpieczniejsze aktualizacje:** podpis ed25519 niezależny od GitHuba (weryfikowany przed instalacją; włączany kluczem – patrz docs/AKTUALIZACJE.md), etapowe wdrożenie z „kanarkiem” (jeden zły build nie rozejdzie się na cały rój) i powrót do poprzedniej wersji, gdy nowa wpadnie w pętlę restartów.
- **Precyzyjny dziennik:** poziom „wszystko” zapisuje każde żądanie (kto, wynik, rozmiar, czas) i pełny ślad po awarii; sekrety (klucze, hasła) są maskowane. Poziom ustawiasz w ustawieniach urządzenia.
- **Wersja formatu danych:** konfiguracja i stan roju mają numer formatu i migracje – różne wersje w roju nie pomieszają sobie danych.
- **Porządki w kodzie:** model uwierzytelniania spisany i otestowany; skrypt panelu wyniesiony z `index.html` do osobnego pliku (2745 → 190 wierszy), bez zmiany działania. Notatki: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Quality, updates, logging (senior review)
- **Tests gate releases:** CI runs `go vet` and tests (with the race detector) before building – a failing test no longer reaches devices. Added a security scan (govulncheck, staticcheck, gosec).
- **Safer updates:** ed25519 signing independent of GitHub (verified before install; enabled with a key – see docs/AKTUALIZACJE.md), staged rollout with a “canary” (one bad build can’t cascade across the swarm) and a rollback to the previous version when a new one crash-loops.
- **Precise logging:** the “everything” level logs every request (who, result, size, time) and a full trace on a crash; secrets (keys, passwords) are masked. Set the level in the device settings.
- **Data format version:** config and swarm state carry a format number and migrations – different versions in the swarm won’t misread each other’s data.
- **Code tidy-up:** the auth model is written down and tested; the panel script moved out of `index.html` into its own file (2745 → 190 lines), with no behaviour change. Notes: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – 质量、更新、日志（资深评审）
- **测试把关发布：**CI 在构建前运行 `go vet` 和测试（带竞态检测）——失败的测试不再到达设备。新增安全扫描（govulncheck、staticcheck、gosec）。
- **更安全的更新：**独立于 GitHub 的 ed25519 签名（安装前验证；用密钥启用——见 docs/AKTUALIZACJE.md）、带“金丝雀”的分阶段推送（一个坏版本不会扩散到整个蜂群），以及新版本反复重启时回退到上一版本。
- **精确日志：**“全部”级别记录每个请求（谁、结果、大小、用时）以及崩溃时的完整堆栈；密钥、密码等会被遮蔽。级别在设备设置中调整。
- **数据格式版本：**配置和蜂群状态带有格式编号和迁移——蜂群中不同版本不会误读彼此的数据。
- **代码整理：**认证模型已写入文档并有测试；面板脚本从 `index.html` 移到独立文件（2745 → 190 行），行为不变。说明：docs/UWIERZYTELNIANIE.md、docs/ZAKRES.md。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – गुणवत्ता, अपडेट, लॉग (वरिष्ठ समीक्षा)
- **टेस्ट रिलीज़ पर पहरा देते हैं:** CI बिल्ड से पहले `go vet` और टेस्ट (रेस डिटेक्टर के साथ) चलाता है – विफल टेस्ट अब डिवाइसों तक नहीं पहुँचेगा। सुरक्षा स्कैन जोड़ा गया (govulncheck, staticcheck, gosec)।
- **सुरक्षित अपडेट:** GitHub से स्वतंत्र ed25519 हस्ताक्षर (इंस्टॉल से पहले सत्यापित; कुंजी से चालू – देखें docs/AKTUALIZACJE.md), “कैनरी” के साथ चरणबद्ध रोलआउट (एक खराब बिल्ड पूरे झुंड में नहीं फैलेगा) और नया संस्करण बार-बार रीस्टार्ट होने पर पिछले संस्करण पर वापसी।
- **सटीक लॉग:** “सब कुछ” स्तर हर अनुरोध (कौन, परिणाम, आकार, समय) और क्रैश पर पूरा ट्रेस दर्ज करता है; कुंजियाँ, पासवर्ड छिपाए जाते हैं। स्तर डिवाइस सेटिंग में तय करें।
- **डेटा प्रारूप संस्करण:** कॉन्फ़िगरेशन और झुंड स्थिति में प्रारूप संख्या और माइग्रेशन – झुंड में अलग-अलग संस्करण एक-दूसरे का डेटा गलत नहीं पढ़ेंगे।
- **कोड व्यवस्थित:** प्रमाणीकरण मॉडल लिखित और परीक्षित; पैनल स्क्रिप्ट `index.html` से अलग फ़ाइल में (2745 → 190 पंक्तियाँ), व्यवहार अपरिवर्तित। नोट: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Calidad, actualizaciones, registro (revisión sénior)
- **Las pruebas controlan las publicaciones:** CI ejecuta `go vet` y las pruebas (con detector de carreras) antes de compilar – una prueba fallida ya no llega a los dispositivos. Se añadió un escaneo de seguridad (govulncheck, staticcheck, gosec).
- **Actualizaciones más seguras:** firma ed25519 independiente de GitHub (verificada antes de instalar; se activa con una clave – ver docs/AKTUALIZACJE.md), despliegue por fases con «canario» (un build malo no se propaga a todo el enjambre) y vuelta a la versión anterior cuando una nueva entra en bucle de reinicios.
- **Registro preciso:** el nivel «todo» registra cada solicitud (quién, resultado, tamaño, tiempo) y una traza completa tras un fallo; los secretos (claves, contraseñas) se ocultan. El nivel se ajusta en los ajustes del dispositivo.
- **Versión del formato de datos:** la configuración y el estado del enjambre llevan un número de formato y migraciones – versiones distintas en el enjambre no malinterpretan sus datos.
- **Orden en el código:** el modelo de autenticación está documentado y probado; el script del panel se sacó de `index.html` a su propio archivo (2745 → 190 líneas), sin cambios de comportamiento. Notas: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Qualité, mises à jour, journal (revue senior)
- **Les tests verrouillent les publications :** la CI lance `go vet` et les tests (avec détecteur de concurrence) avant de compiler – un test en échec n’atteint plus les appareils. Ajout d’un scan de sécurité (govulncheck, staticcheck, gosec).
- **Mises à jour plus sûres :** signature ed25519 indépendante de GitHub (vérifiée avant l’installation ; activée avec une clé – voir docs/AKTUALIZACJE.md), déploiement par étapes avec « canari » (un mauvais build ne se propage pas à tout l’essaim) et retour à la version précédente quand une nouvelle boucle au redémarrage.
- **Journal précis :** le niveau « tout » journalise chaque requête (qui, résultat, taille, durée) et une trace complète après un plantage ; les secrets (clés, mots de passe) sont masqués. Le niveau se règle dans les réglages de l’appareil.
- **Version du format des données :** la configuration et l’état de l’essaim portent un numéro de format et des migrations – des versions différentes dans l’essaim ne se trompent pas sur les données de l’autre.
- **Nettoyage du code :** le modèle d’authentification est documenté et testé ; le script du panneau sorti de `index.html` vers son propre fichier (2745 → 190 lignes), sans changement de comportement. Notes : docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Якість, оновлення, журнал (огляд сеньйора)
- **Тести стережуть випуски:** CI запускає `go vet` і тести (з детектором гонок) перед складанням – зламаний тест більше не потрапить на пристрої. Додано скан безпеки (govulncheck, staticcheck, gosec).
- **Безпечніші оновлення:** підпис ed25519 незалежно від GitHub (перевіряється перед встановленням; вмикається ключем – див. docs/AKTUALIZACJE.md), поетапне розгортання з «канаркою» (один поганий build не розійдеться на весь рій) і повернення до попередньої версії, коли нова зациклюється на перезапусках.
- **Точний журнал:** рівень «усе» записує кожен запит (хто, результат, розмір, час) і повний слід після збою; секрети (ключі, паролі) масковано. Рівень встановлюєш у налаштуваннях пристрою.
- **Версія формату даних:** конфігурація і стан рою мають номер формату й міграції – різні версії в рої не переплутають дані.
- **Лад у коді:** модель автентифікації описано й покрито тестами; скрипт панелі винесено з `index.html` в окремий файл (2745 → 190 рядків), без зміни поведінки. Нотатки: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

## Commity od v0.7.1-beta.57


Pełna lista zmian (`v0.7.1-beta.57...v0.7.1-beta.59`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.57

- Tytuł: I am THE SWARM v0.7.1 beta 57
- Opublikowano: 2026-12-11T03:37:18Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-10 – Jakość, aktualizacje, dziennik (przegląd seniora)
- **Testy pilnują wydań:** CI uruchamia `go vet` i testy (z wykrywaniem wyścigów) przed budowaniem – zepsuty test nie trafi już na urządzenia. Doszedł też skan bezpieczeństwa (govulncheck, staticcheck, gosec).
- **Bezpieczniejsze aktualizacje:** podpis ed25519 niezależny od GitHuba (weryfikowany przed instalacją; włączany kluczem – patrz docs/AKTUALIZACJE.md), etapowe wdrożenie z „kanarkiem” (jeden zły build nie rozejdzie się na cały rój) i powrót do poprzedniej wersji, gdy nowa wpadnie w pętlę restartów.
- **Precyzyjny dziennik:** poziom „wszystko” zapisuje każde żądanie (kto, wynik, rozmiar, czas) i pełny ślad po awarii; sekrety (klucze, hasła) są maskowane. Poziom ustawiasz w ustawieniach urządzenia.
- **Wersja formatu danych:** konfiguracja i stan roju mają numer formatu i migracje – różne wersje w roju nie pomieszają sobie danych.
- **Porządki w kodzie:** model uwierzytelniania spisany i otestowany; skrypt panelu wyniesiony z `index.html` do osobnego pliku (2745 → 190 wierszy), bez zmiany działania. Notatki: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Quality, updates, logging (senior review)
- **Tests gate releases:** CI runs `go vet` and tests (with the race detector) before building – a failing test no longer reaches devices. Added a security scan (govulncheck, staticcheck, gosec).
- **Safer updates:** ed25519 signing independent of GitHub (verified before install; enabled with a key – see docs/AKTUALIZACJE.md), staged rollout with a “canary” (one bad build can’t cascade across the swarm) and a rollback to the previous version when a new one crash-loops.
- **Precise logging:** the “everything” level logs every request (who, result, size, time) and a full trace on a crash; secrets (keys, passwords) are masked. Set the level in the device settings.
- **Data format version:** config and swarm state carry a format number and migrations – different versions in the swarm won’t misread each other’s data.
- **Code tidy-up:** the auth model is written down and tested; the panel script moved out of `index.html` into its own file (2745 → 190 lines), with no behaviour change. Notes: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – 质量、更新、日志（资深评审）
- **测试把关发布：**CI 在构建前运行 `go vet` 和测试（带竞态检测）——失败的测试不再到达设备。新增安全扫描（govulncheck、staticcheck、gosec）。
- **更安全的更新：**独立于 GitHub 的 ed25519 签名（安装前验证；用密钥启用——见 docs/AKTUALIZACJE.md）、带“金丝雀”的分阶段推送（一个坏版本不会扩散到整个蜂群），以及新版本反复重启时回退到上一版本。
- **精确日志：**“全部”级别记录每个请求（谁、结果、大小、用时）以及崩溃时的完整堆栈；密钥、密码等会被遮蔽。级别在设备设置中调整。
- **数据格式版本：**配置和蜂群状态带有格式编号和迁移——蜂群中不同版本不会误读彼此的数据。
- **代码整理：**认证模型已写入文档并有测试；面板脚本从 `index.html` 移到独立文件（2745 → 190 行），行为不变。说明：docs/UWIERZYTELNIANIE.md、docs/ZAKRES.md。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – गुणवत्ता, अपडेट, लॉग (वरिष्ठ समीक्षा)
- **टेस्ट रिलीज़ पर पहरा देते हैं:** CI बिल्ड से पहले `go vet` और टेस्ट (रेस डिटेक्टर के साथ) चलाता है – विफल टेस्ट अब डिवाइसों तक नहीं पहुँचेगा। सुरक्षा स्कैन जोड़ा गया (govulncheck, staticcheck, gosec)।
- **सुरक्षित अपडेट:** GitHub से स्वतंत्र ed25519 हस्ताक्षर (इंस्टॉल से पहले सत्यापित; कुंजी से चालू – देखें docs/AKTUALIZACJE.md), “कैनरी” के साथ चरणबद्ध रोलआउट (एक खराब बिल्ड पूरे झुंड में नहीं फैलेगा) और नया संस्करण बार-बार रीस्टार्ट होने पर पिछले संस्करण पर वापसी।
- **सटीक लॉग:** “सब कुछ” स्तर हर अनुरोध (कौन, परिणाम, आकार, समय) और क्रैश पर पूरा ट्रेस दर्ज करता है; कुंजियाँ, पासवर्ड छिपाए जाते हैं। स्तर डिवाइस सेटिंग में तय करें।
- **डेटा प्रारूप संस्करण:** कॉन्फ़िगरेशन और झुंड स्थिति में प्रारूप संख्या और माइग्रेशन – झुंड में अलग-अलग संस्करण एक-दूसरे का डेटा गलत नहीं पढ़ेंगे।
- **कोड व्यवस्थित:** प्रमाणीकरण मॉडल लिखित और परीक्षित; पैनल स्क्रिप्ट `index.html` से अलग फ़ाइल में (2745 → 190 पंक्तियाँ), व्यवहार अपरिवर्तित। नोट: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Calidad, actualizaciones, registro (revisión sénior)
- **Las pruebas controlan las publicaciones:** CI ejecuta `go vet` y las pruebas (con detector de carreras) antes de compilar – una prueba fallida ya no llega a los dispositivos. Se añadió un escaneo de seguridad (govulncheck, staticcheck, gosec).
- **Actualizaciones más seguras:** firma ed25519 independiente de GitHub (verificada antes de instalar; se activa con una clave – ver docs/AKTUALIZACJE.md), despliegue por fases con «canario» (un build malo no se propaga a todo el enjambre) y vuelta a la versión anterior cuando una nueva entra en bucle de reinicios.
- **Registro preciso:** el nivel «todo» registra cada solicitud (quién, resultado, tamaño, tiempo) y una traza completa tras un fallo; los secretos (claves, contraseñas) se ocultan. El nivel se ajusta en los ajustes del dispositivo.
- **Versión del formato de datos:** la configuración y el estado del enjambre llevan un número de formato y migraciones – versiones distintas en el enjambre no malinterpretan sus datos.
- **Orden en el código:** el modelo de autenticación está documentado y probado; el script del panel se sacó de `index.html` a su propio archivo (2745 → 190 líneas), sin cambios de comportamiento. Notas: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Qualité, mises à jour, journal (revue senior)
- **Les tests verrouillent les publications :** la CI lance `go vet` et les tests (avec détecteur de concurrence) avant de compiler – un test en échec n’atteint plus les appareils. Ajout d’un scan de sécurité (govulncheck, staticcheck, gosec).
- **Mises à jour plus sûres :** signature ed25519 indépendante de GitHub (vérifiée avant l’installation ; activée avec une clé – voir docs/AKTUALIZACJE.md), déploiement par étapes avec « canari » (un mauvais build ne se propage pas à tout l’essaim) et retour à la version précédente quand une nouvelle boucle au redémarrage.
- **Journal précis :** le niveau « tout » journalise chaque requête (qui, résultat, taille, durée) et une trace complète après un plantage ; les secrets (clés, mots de passe) sont masqués. Le niveau se règle dans les réglages de l’appareil.
- **Version du format des données :** la configuration et l’état de l’essaim portent un numéro de format et des migrations – des versions différentes dans l’essaim ne se trompent pas sur les données de l’autre.
- **Nettoyage du code :** le modèle d’authentification est documenté et testé ; le script du panneau sorti de `index.html` vers son propre fichier (2745 → 190 lignes), sans changement de comportement. Notes : docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Якість, оновлення, журнал (огляд сеньйора)
- **Тести стережуть випуски:** CI запускає `go vet` і тести (з детектором гонок) перед складанням – зламаний тест більше не потрапить на пристрої. Додано скан безпеки (govulncheck, staticcheck, gosec).
- **Безпечніші оновлення:** підпис ed25519 незалежно від GitHub (перевіряється перед встановленням; вмикається ключем – див. docs/AKTUALIZACJE.md), поетапне розгортання з «канаркою» (один поганий build не розійдеться на весь рій) і повернення до попередньої версії, коли нова зациклюється на перезапусках.
- **Точний журнал:** рівень «усе» записує кожен запит (хто, результат, розмір, час) і повний слід після збою; секрети (ключі, паролі) масковано. Рівень встановлюєш у налаштуваннях пристрою.
- **Версія формату даних:** конфігурація і стан рою мають номер формату й міграції – різні версії в рої не переплутають дані.
- **Лад у коді:** модель автентифікації описано й покрито тестами; скрипт панелі винесено з `index.html` в окремий файл (2745 → 190 рядків), без зміни поведінки. Нотатки: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

## Commity od v0.7.1-beta.56

- Chat: describe/transcribe attachments a text model can't read (vision for images, whisper for audio/video), cache in the conversation, substitute for text models; add hidden-by-default 'show descriptions' toggle; i18n (a87c923)
- Tutorial: add 'Where the app data is' (portable mode, migration); translate to 6 langs (b347d27)
- Chat: text model no longer blocked by images in history — strip old images when current message is text; still route to vision when current message has an image (6655713)
- Portable data dir: store app data (config, state, logs, cache) next to the executable when writable, else OS dir; migrate from old location on first start; models/downloads/outputs stay put (90e5ad9)
- Tool errors: append program output tail to the error and log full output (not just 'exit status N') (55667d0)
- Dynamic sections: cap long browse lists (Suggested, Programs) with internal scroll so sections below rise (a132e47)
- Dynamic sections: grid cards size to content (align-items:start), no empty stretch (1b6d216)
- Tutorial: update info moved to Settings; add signing notes; translate to 6 langs (8ee2467)
- Remove dead helpers logVrb and recoverPanic (staticcheck U1000) (66929c7)

Pełna lista zmian (`v0.7.1-beta.56...v0.7.1-beta.57`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.56

- Tytuł: I am THE SWARM v0.7.1 beta 56
- Opublikowano: 2026-12-11T02:02:40Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-10 – Jakość, aktualizacje, dziennik (przegląd seniora)
- **Testy pilnują wydań:** CI uruchamia `go vet` i testy (z wykrywaniem wyścigów) przed budowaniem – zepsuty test nie trafi już na urządzenia. Doszedł też skan bezpieczeństwa (govulncheck, staticcheck, gosec).
- **Bezpieczniejsze aktualizacje:** podpis ed25519 niezależny od GitHuba (weryfikowany przed instalacją; włączany kluczem – patrz docs/AKTUALIZACJE.md), etapowe wdrożenie z „kanarkiem” (jeden zły build nie rozejdzie się na cały rój) i powrót do poprzedniej wersji, gdy nowa wpadnie w pętlę restartów.
- **Precyzyjny dziennik:** poziom „wszystko” zapisuje każde żądanie (kto, wynik, rozmiar, czas) i pełny ślad po awarii; sekrety (klucze, hasła) są maskowane. Poziom ustawiasz w ustawieniach urządzenia.
- **Wersja formatu danych:** konfiguracja i stan roju mają numer formatu i migracje – różne wersje w roju nie pomieszają sobie danych.
- **Porządki w kodzie:** model uwierzytelniania spisany i otestowany; skrypt panelu wyniesiony z `index.html` do osobnego pliku (2745 → 190 wierszy), bez zmiany działania. Notatki: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Quality, updates, logging (senior review)
- **Tests gate releases:** CI runs `go vet` and tests (with the race detector) before building – a failing test no longer reaches devices. Added a security scan (govulncheck, staticcheck, gosec).
- **Safer updates:** ed25519 signing independent of GitHub (verified before install; enabled with a key – see docs/AKTUALIZACJE.md), staged rollout with a “canary” (one bad build can’t cascade across the swarm) and a rollback to the previous version when a new one crash-loops.
- **Precise logging:** the “everything” level logs every request (who, result, size, time) and a full trace on a crash; secrets (keys, passwords) are masked. Set the level in the device settings.
- **Data format version:** config and swarm state carry a format number and migrations – different versions in the swarm won’t misread each other’s data.
- **Code tidy-up:** the auth model is written down and tested; the panel script moved out of `index.html` into its own file (2745 → 190 lines), with no behaviour change. Notes: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – 质量、更新、日志（资深评审）
- **测试把关发布：**CI 在构建前运行 `go vet` 和测试（带竞态检测）——失败的测试不再到达设备。新增安全扫描（govulncheck、staticcheck、gosec）。
- **更安全的更新：**独立于 GitHub 的 ed25519 签名（安装前验证；用密钥启用——见 docs/AKTUALIZACJE.md）、带“金丝雀”的分阶段推送（一个坏版本不会扩散到整个蜂群），以及新版本反复重启时回退到上一版本。
- **精确日志：**“全部”级别记录每个请求（谁、结果、大小、用时）以及崩溃时的完整堆栈；密钥、密码等会被遮蔽。级别在设备设置中调整。
- **数据格式版本：**配置和蜂群状态带有格式编号和迁移——蜂群中不同版本不会误读彼此的数据。
- **代码整理：**认证模型已写入文档并有测试；面板脚本从 `index.html` 移到独立文件（2745 → 190 行），行为不变。说明：docs/UWIERZYTELNIANIE.md、docs/ZAKRES.md。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – गुणवत्ता, अपडेट, लॉग (वरिष्ठ समीक्षा)
- **टेस्ट रिलीज़ पर पहरा देते हैं:** CI बिल्ड से पहले `go vet` और टेस्ट (रेस डिटेक्टर के साथ) चलाता है – विफल टेस्ट अब डिवाइसों तक नहीं पहुँचेगा। सुरक्षा स्कैन जोड़ा गया (govulncheck, staticcheck, gosec)।
- **सुरक्षित अपडेट:** GitHub से स्वतंत्र ed25519 हस्ताक्षर (इंस्टॉल से पहले सत्यापित; कुंजी से चालू – देखें docs/AKTUALIZACJE.md), “कैनरी” के साथ चरणबद्ध रोलआउट (एक खराब बिल्ड पूरे झुंड में नहीं फैलेगा) और नया संस्करण बार-बार रीस्टार्ट होने पर पिछले संस्करण पर वापसी।
- **सटीक लॉग:** “सब कुछ” स्तर हर अनुरोध (कौन, परिणाम, आकार, समय) और क्रैश पर पूरा ट्रेस दर्ज करता है; कुंजियाँ, पासवर्ड छिपाए जाते हैं। स्तर डिवाइस सेटिंग में तय करें।
- **डेटा प्रारूप संस्करण:** कॉन्फ़िगरेशन और झुंड स्थिति में प्रारूप संख्या और माइग्रेशन – झुंड में अलग-अलग संस्करण एक-दूसरे का डेटा गलत नहीं पढ़ेंगे।
- **कोड व्यवस्थित:** प्रमाणीकरण मॉडल लिखित और परीक्षित; पैनल स्क्रिप्ट `index.html` से अलग फ़ाइल में (2745 → 190 पंक्तियाँ), व्यवहार अपरिवर्तित। नोट: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Calidad, actualizaciones, registro (revisión sénior)
- **Las pruebas controlan las publicaciones:** CI ejecuta `go vet` y las pruebas (con detector de carreras) antes de compilar – una prueba fallida ya no llega a los dispositivos. Se añadió un escaneo de seguridad (govulncheck, staticcheck, gosec).
- **Actualizaciones más seguras:** firma ed25519 independiente de GitHub (verificada antes de instalar; se activa con una clave – ver docs/AKTUALIZACJE.md), despliegue por fases con «canario» (un build malo no se propaga a todo el enjambre) y vuelta a la versión anterior cuando una nueva entra en bucle de reinicios.
- **Registro preciso:** el nivel «todo» registra cada solicitud (quién, resultado, tamaño, tiempo) y una traza completa tras un fallo; los secretos (claves, contraseñas) se ocultan. El nivel se ajusta en los ajustes del dispositivo.
- **Versión del formato de datos:** la configuración y el estado del enjambre llevan un número de formato y migraciones – versiones distintas en el enjambre no malinterpretan sus datos.
- **Orden en el código:** el modelo de autenticación está documentado y probado; el script del panel se sacó de `index.html` a su propio archivo (2745 → 190 líneas), sin cambios de comportamiento. Notas: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Qualité, mises à jour, journal (revue senior)
- **Les tests verrouillent les publications :** la CI lance `go vet` et les tests (avec détecteur de concurrence) avant de compiler – un test en échec n’atteint plus les appareils. Ajout d’un scan de sécurité (govulncheck, staticcheck, gosec).
- **Mises à jour plus sûres :** signature ed25519 indépendante de GitHub (vérifiée avant l’installation ; activée avec une clé – voir docs/AKTUALIZACJE.md), déploiement par étapes avec « canari » (un mauvais build ne se propage pas à tout l’essaim) et retour à la version précédente quand une nouvelle boucle au redémarrage.
- **Journal précis :** le niveau « tout » journalise chaque requête (qui, résultat, taille, durée) et une trace complète après un plantage ; les secrets (clés, mots de passe) sont masqués. Le niveau se règle dans les réglages de l’appareil.
- **Version du format des données :** la configuration et l’état de l’essaim portent un numéro de format et des migrations – des versions différentes dans l’essaim ne se trompent pas sur les données de l’autre.
- **Nettoyage du code :** le modèle d’authentification est documenté et testé ; le script du panneau sorti de `index.html` vers son propre fichier (2745 → 190 lignes), sans changement de comportement. Notes : docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Якість, оновлення, журнал (огляд сеньйора)
- **Тести стережуть випуски:** CI запускає `go vet` і тести (з детектором гонок) перед складанням – зламаний тест більше не потрапить на пристрої. Додано скан безпеки (govulncheck, staticcheck, gosec).
- **Безпечніші оновлення:** підпис ed25519 незалежно від GitHub (перевіряється перед встановленням; вмикається ключем – див. docs/AKTUALIZACJE.md), поетапне розгортання з «канаркою» (один поганий build не розійдеться на весь рій) і повернення до попередньої версії, коли нова зациклюється на перезапусках.
- **Точний журнал:** рівень «усе» записує кожен запит (хто, результат, розмір, час) і повний слід після збою; секрети (ключі, паролі) масковано. Рівень встановлюєш у налаштуваннях пристрою.
- **Версія формату даних:** конфігурація і стан рою мають номер формату й міграції – різні версії в рої не переплутають дані.
- **Лад у коді:** модель автентифікації описано й покрито тестами; скрипт панелі винесено з `index.html` в окремий файл (2745 → 190 рядків), без зміни поведінки. Нотатки: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

## Commity od v0.7.1-beta.55

- Chat: sticky auto-scroll to latest + floating '⬇ Najnowsze' button (763baba)

Pełna lista zmian (`v0.7.1-beta.55...v0.7.1-beta.56`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.55

- Tytuł: I am THE SWARM v0.7.1 beta 55
- Opublikowano: 2026-12-11T01:53:40Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-10 – Jakość, aktualizacje, dziennik (przegląd seniora)
- **Testy pilnują wydań:** CI uruchamia `go vet` i testy (z wykrywaniem wyścigów) przed budowaniem – zepsuty test nie trafi już na urządzenia. Doszedł też skan bezpieczeństwa (govulncheck, staticcheck, gosec).
- **Bezpieczniejsze aktualizacje:** podpis ed25519 niezależny od GitHuba (weryfikowany przed instalacją; włączany kluczem – patrz docs/AKTUALIZACJE.md), etapowe wdrożenie z „kanarkiem” (jeden zły build nie rozejdzie się na cały rój) i powrót do poprzedniej wersji, gdy nowa wpadnie w pętlę restartów.
- **Precyzyjny dziennik:** poziom „wszystko” zapisuje każde żądanie (kto, wynik, rozmiar, czas) i pełny ślad po awarii; sekrety (klucze, hasła) są maskowane. Poziom ustawiasz w ustawieniach urządzenia.
- **Wersja formatu danych:** konfiguracja i stan roju mają numer formatu i migracje – różne wersje w roju nie pomieszają sobie danych.
- **Porządki w kodzie:** model uwierzytelniania spisany i otestowany; skrypt panelu wyniesiony z `index.html` do osobnego pliku (2745 → 190 wierszy), bez zmiany działania. Notatki: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Quality, updates, logging (senior review)
- **Tests gate releases:** CI runs `go vet` and tests (with the race detector) before building – a failing test no longer reaches devices. Added a security scan (govulncheck, staticcheck, gosec).
- **Safer updates:** ed25519 signing independent of GitHub (verified before install; enabled with a key – see docs/AKTUALIZACJE.md), staged rollout with a “canary” (one bad build can’t cascade across the swarm) and a rollback to the previous version when a new one crash-loops.
- **Precise logging:** the “everything” level logs every request (who, result, size, time) and a full trace on a crash; secrets (keys, passwords) are masked. Set the level in the device settings.
- **Data format version:** config and swarm state carry a format number and migrations – different versions in the swarm won’t misread each other’s data.
- **Code tidy-up:** the auth model is written down and tested; the panel script moved out of `index.html` into its own file (2745 → 190 lines), with no behaviour change. Notes: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – 质量、更新、日志（资深评审）
- **测试把关发布：**CI 在构建前运行 `go vet` 和测试（带竞态检测）——失败的测试不再到达设备。新增安全扫描（govulncheck、staticcheck、gosec）。
- **更安全的更新：**独立于 GitHub 的 ed25519 签名（安装前验证；用密钥启用——见 docs/AKTUALIZACJE.md）、带“金丝雀”的分阶段推送（一个坏版本不会扩散到整个蜂群），以及新版本反复重启时回退到上一版本。
- **精确日志：**“全部”级别记录每个请求（谁、结果、大小、用时）以及崩溃时的完整堆栈；密钥、密码等会被遮蔽。级别在设备设置中调整。
- **数据格式版本：**配置和蜂群状态带有格式编号和迁移——蜂群中不同版本不会误读彼此的数据。
- **代码整理：**认证模型已写入文档并有测试；面板脚本从 `index.html` 移到独立文件（2745 → 190 行），行为不变。说明：docs/UWIERZYTELNIANIE.md、docs/ZAKRES.md。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – गुणवत्ता, अपडेट, लॉग (वरिष्ठ समीक्षा)
- **टेस्ट रिलीज़ पर पहरा देते हैं:** CI बिल्ड से पहले `go vet` और टेस्ट (रेस डिटेक्टर के साथ) चलाता है – विफल टेस्ट अब डिवाइसों तक नहीं पहुँचेगा। सुरक्षा स्कैन जोड़ा गया (govulncheck, staticcheck, gosec)।
- **सुरक्षित अपडेट:** GitHub से स्वतंत्र ed25519 हस्ताक्षर (इंस्टॉल से पहले सत्यापित; कुंजी से चालू – देखें docs/AKTUALIZACJE.md), “कैनरी” के साथ चरणबद्ध रोलआउट (एक खराब बिल्ड पूरे झुंड में नहीं फैलेगा) और नया संस्करण बार-बार रीस्टार्ट होने पर पिछले संस्करण पर वापसी।
- **सटीक लॉग:** “सब कुछ” स्तर हर अनुरोध (कौन, परिणाम, आकार, समय) और क्रैश पर पूरा ट्रेस दर्ज करता है; कुंजियाँ, पासवर्ड छिपाए जाते हैं। स्तर डिवाइस सेटिंग में तय करें।
- **डेटा प्रारूप संस्करण:** कॉन्फ़िगरेशन और झुंड स्थिति में प्रारूप संख्या और माइग्रेशन – झुंड में अलग-अलग संस्करण एक-दूसरे का डेटा गलत नहीं पढ़ेंगे।
- **कोड व्यवस्थित:** प्रमाणीकरण मॉडल लिखित और परीक्षित; पैनल स्क्रिप्ट `index.html` से अलग फ़ाइल में (2745 → 190 पंक्तियाँ), व्यवहार अपरिवर्तित। नोट: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Calidad, actualizaciones, registro (revisión sénior)
- **Las pruebas controlan las publicaciones:** CI ejecuta `go vet` y las pruebas (con detector de carreras) antes de compilar – una prueba fallida ya no llega a los dispositivos. Se añadió un escaneo de seguridad (govulncheck, staticcheck, gosec).
- **Actualizaciones más seguras:** firma ed25519 independiente de GitHub (verificada antes de instalar; se activa con una clave – ver docs/AKTUALIZACJE.md), despliegue por fases con «canario» (un build malo no se propaga a todo el enjambre) y vuelta a la versión anterior cuando una nueva entra en bucle de reinicios.
- **Registro preciso:** el nivel «todo» registra cada solicitud (quién, resultado, tamaño, tiempo) y una traza completa tras un fallo; los secretos (claves, contraseñas) se ocultan. El nivel se ajusta en los ajustes del dispositivo.
- **Versión del formato de datos:** la configuración y el estado del enjambre llevan un número de formato y migraciones – versiones distintas en el enjambre no malinterpretan sus datos.
- **Orden en el código:** el modelo de autenticación está documentado y probado; el script del panel se sacó de `index.html` a su propio archivo (2745 → 190 líneas), sin cambios de comportamiento. Notas: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Qualité, mises à jour, journal (revue senior)
- **Les tests verrouillent les publications :** la CI lance `go vet` et les tests (avec détecteur de concurrence) avant de compiler – un test en échec n’atteint plus les appareils. Ajout d’un scan de sécurité (govulncheck, staticcheck, gosec).
- **Mises à jour plus sûres :** signature ed25519 indépendante de GitHub (vérifiée avant l’installation ; activée avec une clé – voir docs/AKTUALIZACJE.md), déploiement par étapes avec « canari » (un mauvais build ne se propage pas à tout l’essaim) et retour à la version précédente quand une nouvelle boucle au redémarrage.
- **Journal précis :** le niveau « tout » journalise chaque requête (qui, résultat, taille, durée) et une trace complète après un plantage ; les secrets (clés, mots de passe) sont masqués. Le niveau se règle dans les réglages de l’appareil.
- **Version du format des données :** la configuration et l’état de l’essaim portent un numéro de format et des migrations – des versions différentes dans l’essaim ne se trompent pas sur les données de l’autre.
- **Nettoyage du code :** le modèle d’authentification est documenté et testé ; le script du panneau sorti de `index.html` vers son propre fichier (2745 → 190 lignes), sans changement de comportement. Notes : docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Якість, оновлення, журнал (огляд сеньйора)
- **Тести стережуть випуски:** CI запускає `go vet` і тести (з детектором гонок) перед складанням – зламаний тест більше не потрапить на пристрої. Додано скан безпеки (govulncheck, staticcheck, gosec).
- **Безпечніші оновлення:** підпис ed25519 незалежно від GitHub (перевіряється перед встановленням; вмикається ключем – див. docs/AKTUALIZACJE.md), поетапне розгортання з «канаркою» (один поганий build не розійдеться на весь рій) і повернення до попередньої версії, коли нова зациклюється на перезапусках.
- **Точний журнал:** рівень «усе» записує кожен запит (хто, результат, розмір, час) і повний слід після збою; секрети (ключі, паролі) масковано. Рівень встановлюєш у налаштуваннях пристрою.
- **Версія формату даних:** конфігурація і стан рою мають номер формату й міграції – різні версії в рої не переплутають дані.
- **Лад у коді:** модель автентифікації описано й покрито тестами; скрипт панелі винесено з `index.html` в окремий файл (2745 → 190 рядків), без зміни поведінки. Нотатки: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

## Commity od v0.7.1-beta.50

- i18n: translate this session's new UI strings into all languages (en/es/fr/zh/hi/uk) (836b006)
- Narzędzia: rename 'Dodaj narzędzie' -> 'Dodaj narzędzia' (section header + i18n keys) (19f98d3)
- Panel: update info only on Pulpit + Ustawienia (tab dot) + per-device Urządzenia (37b375f)
- Models: delete a model from devices (UI) (783c87e)
- Re-enable cross-device actions: proxy CSRF strip + download mgmt (now signed) (c1da849)
- Action signing stage 3: verify/enforce on the server (setting, default off) (f5a0aee)
- Action signing stage 2: browser signs state-changing requests (787d271)
- Encrypt the state file at rest (AES-256-GCM, key from cluster key) (f958734)
- Action signing: ephemeral session-bound keys (no key at rest) (3978565)
- Per-user action signing: server foundation (stage 1, non-blocking) (3b6a009)
- Downloads: manage only on the target device + info note (revert CSRF bypass) (d0f9c1e)
- Panel: wrap long content in table cells (overflow-wrap/word-break) (8a23d34)
- Fix: node-proxy actions rejected as CSRF on the target device (b1a5735)
- Update signing: per-swarm trusted key (own offline key), not a baked constant (a997847)
- Audit round 4: 1h attack battery + 1000 usage simulations, no new findings (01c9673)
- Harden: per-account in-flight job cap; audit round 3 (offensive) (3abef63)
- CI: promote govulncheck to blocking (scan gates release) (e83d8c8)
- Fix IPv6 address formatting: net.JoinHostPort instead of %s:%d (go vet hostport) (8c0b2bd)
- i18n + changelog for the senior-review batch (CI gate, logging, updater, auth, schema, panel split) (66e96ef)
- docs: scope note (core vs extensions) from the senior review (8cbe2b6)
- Panel: extract the 2555-line inline script to web/app.js (2432583)
- State/config schema versioning with ordered migrations (f1f8e84)
- Auth: pin credential primitives with tests, document the model (6c0ec0b)
- Updater hardening: ed25519 signing (graceful), canary-halt staged rollout, crash-loop rollback (0e03276)
- Logging: levels (normal/verbose/debug), per-request debug log, panic capture, secret masking (2580fec)
- CI: gate all builds on go vet + go test -race; add security scan job (govulncheck/staticcheck/gosec) (2649100)
- Security (BugHunter pass): keep files behind a key when LAN API is open; SSRF guard on model downloads (9f8caaa)
- Download list management, update progress, fixes from 50 failure simulations (WIP before push) (ff7ebe2)
- CI: build with Go 1.26 (supported, security fixes); macOS 12 minimum (042e0cb)
- gofmt security tests (10ffba0)
- Security: block cross-site requests (CSRF) and DNS rebinding, sandbox active files, admin-only dangerous settings (1b8c11a)
- Changelog: panel text wrapping and badge translation (904b273)
- Panel: translate the forced-limits badge, proper plural forms for eased steps (b2d01f8)
- Panel: wrap long descriptions in badges, pills, details and buttons (07b8ba8)

Pełna lista zmian (`v0.7.1-beta.50...v0.7.1-beta.55`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.54

- Tytuł: I am THE SWARM v0.7.1 beta 54
- Opublikowano: 2026-12-10T11:38:12Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-10 – Jakość, aktualizacje, dziennik (przegląd seniora)
- **Testy pilnują wydań:** CI uruchamia `go vet` i testy (z wykrywaniem wyścigów) przed budowaniem – zepsuty test nie trafi już na urządzenia. Doszedł też skan bezpieczeństwa (govulncheck, staticcheck, gosec).
- **Bezpieczniejsze aktualizacje:** podpis ed25519 niezależny od GitHuba (weryfikowany przed instalacją; włączany kluczem – patrz docs/AKTUALIZACJE.md), etapowe wdrożenie z „kanarkiem” (jeden zły build nie rozejdzie się na cały rój) i powrót do poprzedniej wersji, gdy nowa wpadnie w pętlę restartów.
- **Precyzyjny dziennik:** poziom „wszystko” zapisuje każde żądanie (kto, wynik, rozmiar, czas) i pełny ślad po awarii; sekrety (klucze, hasła) są maskowane. Poziom ustawiasz w ustawieniach urządzenia.
- **Wersja formatu danych:** konfiguracja i stan roju mają numer formatu i migracje – różne wersje w roju nie pomieszają sobie danych.
- **Porządki w kodzie:** model uwierzytelniania spisany i otestowany; skrypt panelu wyniesiony z `index.html` do osobnego pliku (2745 → 190 wierszy), bez zmiany działania. Notatki: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Quality, updates, logging (senior review)
- **Tests gate releases:** CI runs `go vet` and tests (with the race detector) before building – a failing test no longer reaches devices. Added a security scan (govulncheck, staticcheck, gosec).
- **Safer updates:** ed25519 signing independent of GitHub (verified before install; enabled with a key – see docs/AKTUALIZACJE.md), staged rollout with a “canary” (one bad build can’t cascade across the swarm) and a rollback to the previous version when a new one crash-loops.
- **Precise logging:** the “everything” level logs every request (who, result, size, time) and a full trace on a crash; secrets (keys, passwords) are masked. Set the level in the device settings.
- **Data format version:** config and swarm state carry a format number and migrations – different versions in the swarm won’t misread each other’s data.
- **Code tidy-up:** the auth model is written down and tested; the panel script moved out of `index.html` into its own file (2745 → 190 lines), with no behaviour change. Notes: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – 质量、更新、日志（资深评审）
- **测试把关发布：**CI 在构建前运行 `go vet` 和测试（带竞态检测）——失败的测试不再到达设备。新增安全扫描（govulncheck、staticcheck、gosec）。
- **更安全的更新：**独立于 GitHub 的 ed25519 签名（安装前验证；用密钥启用——见 docs/AKTUALIZACJE.md）、带“金丝雀”的分阶段推送（一个坏版本不会扩散到整个蜂群），以及新版本反复重启时回退到上一版本。
- **精确日志：**“全部”级别记录每个请求（谁、结果、大小、用时）以及崩溃时的完整堆栈；密钥、密码等会被遮蔽。级别在设备设置中调整。
- **数据格式版本：**配置和蜂群状态带有格式编号和迁移——蜂群中不同版本不会误读彼此的数据。
- **代码整理：**认证模型已写入文档并有测试；面板脚本从 `index.html` 移到独立文件（2745 → 190 行），行为不变。说明：docs/UWIERZYTELNIANIE.md、docs/ZAKRES.md。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – गुणवत्ता, अपडेट, लॉग (वरिष्ठ समीक्षा)
- **टेस्ट रिलीज़ पर पहरा देते हैं:** CI बिल्ड से पहले `go vet` और टेस्ट (रेस डिटेक्टर के साथ) चलाता है – विफल टेस्ट अब डिवाइसों तक नहीं पहुँचेगा। सुरक्षा स्कैन जोड़ा गया (govulncheck, staticcheck, gosec)।
- **सुरक्षित अपडेट:** GitHub से स्वतंत्र ed25519 हस्ताक्षर (इंस्टॉल से पहले सत्यापित; कुंजी से चालू – देखें docs/AKTUALIZACJE.md), “कैनरी” के साथ चरणबद्ध रोलआउट (एक खराब बिल्ड पूरे झुंड में नहीं फैलेगा) और नया संस्करण बार-बार रीस्टार्ट होने पर पिछले संस्करण पर वापसी।
- **सटीक लॉग:** “सब कुछ” स्तर हर अनुरोध (कौन, परिणाम, आकार, समय) और क्रैश पर पूरा ट्रेस दर्ज करता है; कुंजियाँ, पासवर्ड छिपाए जाते हैं। स्तर डिवाइस सेटिंग में तय करें।
- **डेटा प्रारूप संस्करण:** कॉन्फ़िगरेशन और झुंड स्थिति में प्रारूप संख्या और माइग्रेशन – झुंड में अलग-अलग संस्करण एक-दूसरे का डेटा गलत नहीं पढ़ेंगे।
- **कोड व्यवस्थित:** प्रमाणीकरण मॉडल लिखित और परीक्षित; पैनल स्क्रिप्ट `index.html` से अलग फ़ाइल में (2745 → 190 पंक्तियाँ), व्यवहार अपरिवर्तित। नोट: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Calidad, actualizaciones, registro (revisión sénior)
- **Las pruebas controlan las publicaciones:** CI ejecuta `go vet` y las pruebas (con detector de carreras) antes de compilar – una prueba fallida ya no llega a los dispositivos. Se añadió un escaneo de seguridad (govulncheck, staticcheck, gosec).
- **Actualizaciones más seguras:** firma ed25519 independiente de GitHub (verificada antes de instalar; se activa con una clave – ver docs/AKTUALIZACJE.md), despliegue por fases con «canario» (un build malo no se propaga a todo el enjambre) y vuelta a la versión anterior cuando una nueva entra en bucle de reinicios.
- **Registro preciso:** el nivel «todo» registra cada solicitud (quién, resultado, tamaño, tiempo) y una traza completa tras un fallo; los secretos (claves, contraseñas) se ocultan. El nivel se ajusta en los ajustes del dispositivo.
- **Versión del formato de datos:** la configuración y el estado del enjambre llevan un número de formato y migraciones – versiones distintas en el enjambre no malinterpretan sus datos.
- **Orden en el código:** el modelo de autenticación está documentado y probado; el script del panel se sacó de `index.html` a su propio archivo (2745 → 190 líneas), sin cambios de comportamiento. Notas: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Qualité, mises à jour, journal (revue senior)
- **Les tests verrouillent les publications :** la CI lance `go vet` et les tests (avec détecteur de concurrence) avant de compiler – un test en échec n’atteint plus les appareils. Ajout d’un scan de sécurité (govulncheck, staticcheck, gosec).
- **Mises à jour plus sûres :** signature ed25519 indépendante de GitHub (vérifiée avant l’installation ; activée avec une clé – voir docs/AKTUALIZACJE.md), déploiement par étapes avec « canari » (un mauvais build ne se propage pas à tout l’essaim) et retour à la version précédente quand une nouvelle boucle au redémarrage.
- **Journal précis :** le niveau « tout » journalise chaque requête (qui, résultat, taille, durée) et une trace complète après un plantage ; les secrets (clés, mots de passe) sont masqués. Le niveau se règle dans les réglages de l’appareil.
- **Version du format des données :** la configuration et l’état de l’essaim portent un numéro de format et des migrations – des versions différentes dans l’essaim ne se trompent pas sur les données de l’autre.
- **Nettoyage du code :** le modèle d’authentification est documenté et testé ; le script du panneau sorti de `index.html` vers son propre fichier (2745 → 190 lignes), sans changement de comportement. Notes : docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Якість, оновлення, журнал (огляд сеньйора)
- **Тести стережуть випуски:** CI запускає `go vet` і тести (з детектором гонок) перед складанням – зламаний тест більше не потрапить на пристрої. Додано скан безпеки (govulncheck, staticcheck, gosec).
- **Безпечніші оновлення:** підпис ed25519 незалежно від GitHub (перевіряється перед встановленням; вмикається ключем – див. docs/AKTUALIZACJE.md), поетапне розгортання з «канаркою» (один поганий build не розійдеться на весь рій) і повернення до попередньої версії, коли нова зациклюється на перезапусках.
- **Точний журнал:** рівень «усе» записує кожен запит (хто, результат, розмір, час) і повний слід після збою; секрети (ключі, паролі) масковано. Рівень встановлюєш у налаштуваннях пристрою.
- **Версія формату даних:** конфігурація і стан рою мають номер формату й міграції – різні версії в рої не переплутають дані.
- **Лад у коді:** модель автентифікації описано й покрито тестами; скрипт панелі винесено з `index.html` в окремий файл (2745 → 190 рядків), без зміни поведінки. Нотатки: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.


</details>

## Commity od v0.7.1-beta.50

- Fix IPv6 address formatting: net.JoinHostPort instead of %s:%d (go vet hostport) (8c0b2bd)
- i18n + changelog for the senior-review batch (CI gate, logging, updater, auth, schema, panel split) (66e96ef)
- docs: scope note (core vs extensions) from the senior review (8cbe2b6)
- Panel: extract the 2555-line inline script to web/app.js (2432583)
- State/config schema versioning with ordered migrations (f1f8e84)
- Auth: pin credential primitives with tests, document the model (6c0ec0b)
- Updater hardening: ed25519 signing (graceful), canary-halt staged rollout, crash-loop rollback (0e03276)
- Logging: levels (normal/verbose/debug), per-request debug log, panic capture, secret masking (2580fec)
- CI: gate all builds on go vet + go test -race; add security scan job (govulncheck/staticcheck/gosec) (2649100)
- Security (BugHunter pass): keep files behind a key when LAN API is open; SSRF guard on model downloads (9f8caaa)
- Download list management, update progress, fixes from 50 failure simulations (WIP before push) (ff7ebe2)
- CI: build with Go 1.26 (supported, security fixes); macOS 12 minimum (042e0cb)
- gofmt security tests (10ffba0)
- Security: block cross-site requests (CSRF) and DNS rebinding, sandbox active files, admin-only dangerous settings (1b8c11a)
- Changelog: panel text wrapping and badge translation (904b273)
- Panel: translate the forced-limits badge, proper plural forms for eased steps (b2d01f8)
- Panel: wrap long descriptions in badges, pills, details and buttons (07b8ba8)

Pełna lista zmian (`v0.7.1-beta.50...v0.7.1-beta.54`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.52

- Tytuł: I am THE SWARM v0.7.1 beta 52
- Opublikowano: 2026-12-10T08:14:46Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-10 – Bezpieczeństwo, lista pobrań, postęp aktualizacji, odporność na awarie
- **Naprawiona krytyczna luka:** strona internetowa otwarta w przeglądarce na urządzeniu roju mogła wysłać polecenia do panelu (CSRF) i uruchomić dowolny program albo odczytać klucz roju (DNS rebinding). Żądania z innych stron są teraz blokowane, a prawa „tego urządzenia” działają tylko pod adresem 127.0.0.1/localhost.
- Pliki HTML/SVG otwierane w podglądzie działają w izolacji – nie mają dostępu do panelu.
- Zmiana programów narzędzi, folderów, ścieżek silnika i strony www wymaga roli administratora (operator nie może już uruchomić dowolnego programu).
- Nagłówki ochronne panelu, mocniejsze logowanie, limity czasu serwerów, ukryte pliki strony www niedostępne. Raport: [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md).
- **Lista pobrań w zakładce Modele:** ✕ przy każdym zakończonym wpisie i „🧹 Wyczyść zakończone” – do wyboru usunięcie samego wpisu albo wpisu razem z pobranym plikiem. Gotowe wpisy chowają się same (ustawienie: po 1 h, 24 h, 7 dniach albo nigdy); nieudane zostają, aż je usuniesz.
- **Postęp aktualizacji urządzeń:** pasek całej kolejki, pasek przy każdym urządzeniu i etapy (pobieranie → zadania → instalacja → ponowne uruchomienie).
- **50 symulowanych awarii** (padający silnik, odcięta sieć, awaria koordynatora, uszkodzone pliki, przerwane pobieranie…) – naprawione błędy:
  - odpowiedź przerwana przez padający silnik albo bez poprawnych danych nie jest już podawana jako gotowa – zadanie wznawia się na innym urządzeniu;
  - nieznany model nie zawiesza zapytania – rój od razu używa modelu „auto” (w trybie ścisłym: błąd 404);
  - uszkodzony plik ustawień nie blokuje startu – aplikacja wraca do ostatniej dobrej kopii;
  - logowanie przez urządzenie, które nie jest koordynatorem, czasem od razu wylogowywało – teraz sesja działa od razu, a limit prób liczy się dla prawdziwego adresu klienta;
  - urządzenie usunięte z roju w trakcie pracy wraca samo zamiast tkwić poza rojem;
  - ten sam plik nie pobiera się już kilka razy naraz, a dociąganie modelu nie czeka w nieskończoność;
  - wartości spoza zakresu w ustawieniach (np. RAM 500 %, ujemna liczba wątków) są poprawiane.
- Kompilacja na Go 1.26 (poprawki bezpieczeństwa); **macOS 12 lub nowszy**.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Security, download list, update progress, failure resilience
- **Critical vulnerability fixed:** a website opened in a browser on a swarm device could send commands to the panel (CSRF) and run any program, or read the swarm key (DNS rebinding). Requests from other sites are now blocked, and “this device” rights work only at 127.0.0.1/localhost.
- HTML/SVG files opened in the preview are isolated – they cannot access the panel.
- Changing tool programs, folders, engine paths and the website requires the administrator role (an operator can no longer run any program).
- Panel security headers, stronger login, server timeouts, hidden website files no longer served. Report (Polish): [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md).
- **Download list in the Models tab:** ✕ next to every finished entry and “🧹 Clear finished” – remove just the entry or the entry together with the downloaded file. Finished entries hide by themselves (setting: after 1 h, 24 h, 7 days or never); failed ones stay until you remove them.
- **Device update progress:** a bar for the whole queue, a bar for every device and the steps (download → jobs → installation → restart).
- **50 simulated failures** (crashing engine, cut-off network, coordinator failure, damaged files, interrupted download…) – fixed errors:
  - an answer cut off by a crashing engine or with no valid data is no longer reported as finished – the job resumes on another device;
  - an unknown model no longer hangs the request – the swarm uses the “auto” model at once (strict mode: error 404);
  - a damaged settings file does not block the start – the app goes back to the last good copy;
  - logging in through a device that is not the coordinator sometimes logged out at once – now the session works immediately, and the attempt limit counts the real client address;
  - a device removed from the swarm while running comes back by itself instead of staying outside;
  - the same file is no longer downloaded several times at once, and pulling a model no longer waits forever;
  - out-of-range settings (e.g. RAM 500 %, negative thread count) are corrected.
- Built with Go 1.26 (security fixes); **macOS 12 or newer**.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – 安全、下载列表、更新进度、抗故障能力
- **已修复严重漏洞：**在蜂群设备的浏览器中打开的网站可以向面板发送命令（CSRF）并运行任意程序，或读取蜂群密钥（DNS 重绑定）。现在会拦截来自其他网站的请求，“本设备”权限只在 127.0.0.1/localhost 下有效。
- 在预览中打开的 HTML/SVG 文件被隔离，无法访问面板。
- 更改工具程序、文件夹、引擎路径和网站需要管理员角色（操作员不能再运行任意程序）。
- 面板安全响应头、更强的登录保护、服务器超时、不再提供网站的隐藏文件。报告（波兰语）：[docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md)。
- **“模型”标签中的下载列表：**每个已完成条目旁的 ✕ 和“🧹 清除已完成”——可只移除条目，或连同下载的文件一起移除。已完成的条目会自动隐藏（设置：1 小时、24 小时、7 天后或从不）；失败的条目会保留，直到你移除。
- **设备更新进度：**整个队列的进度条、每台设备的进度条和步骤（下载 → 任务 → 安装 → 重新启动）。
- **50 次模拟故障**（引擎崩溃、网络中断、协调者故障、文件损坏、下载中断……）——已修复的错误：
  - 因引擎崩溃而中断或没有有效数据的回答不再被当作完成——任务会在另一台设备上继续；
  - 未知模型不再让请求卡住——蜂群会立即改用 “auto” 模型（严格模式：错误 404）；
  - 损坏的设置文件不再阻止启动——应用会恢复最后一份完好的副本；
  - 通过非协调者设备登录有时会立即被登出——现在会话立即可用，尝试次数限制按真实客户端地址计算；
  - 运行中被移出蜂群的设备会自动回来，而不是停留在蜂群之外；
  - 同一文件不再同时被下载多次，拉取模型也不再无限等待；
  - 超出范围的设置（例如 RAM 500 %、负的线程数）会被纠正。
- 使用 Go 1.26 构建（安全修复）；**需要 macOS 12 或更高版本**。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – सुरक्षा, डाउनलोड सूची, अपडेट प्रगति, विफलता सहनशीलता
- **गंभीर कमज़ोरी ठीक की गई:** झुंड के डिवाइस पर ब्राउज़र में खुली कोई वेबसाइट पैनल को आदेश भेज सकती थी (CSRF) और कोई भी प्रोग्राम चला सकती थी, या झुंड की कुंजी पढ़ सकती थी (DNS rebinding)। अब दूसरी साइटों के अनुरोध रोके जाते हैं, और “यह डिवाइस” अधिकार केवल 127.0.0.1/localhost पर काम करते हैं।
- पूर्वावलोकन में खुली HTML/SVG फ़ाइलें अलग रखी जाती हैं – वे पैनल तक नहीं पहुँच सकतीं।
- टूल के प्रोग्राम, फ़ोल्डर, इंजन के पथ और वेबसाइट बदलने के लिए व्यवस्थापक भूमिका चाहिए (ऑपरेटर अब कोई भी प्रोग्राम नहीं चला सकता)।
- पैनल के सुरक्षा हेडर, मज़बूत लॉगिन, सर्वर समय-सीमाएँ, वेबसाइट की छिपी फ़ाइलें अब उपलब्ध नहीं। रिपोर्ट (पोलिश में): [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md)।
- **मॉडल टैब में डाउनलोड सूची:** हर पूरी हुई प्रविष्टि के पास ✕ और “🧹 पूरे हुए साफ़ करें” – केवल प्रविष्टि हटाएँ या डाउनलोड की गई फ़ाइल सहित। पूरी हुई प्रविष्टियाँ अपने आप छिप जाती हैं (सेटिंग: 1 घंटा, 24 घंटे, 7 दिन बाद या कभी नहीं); विफल प्रविष्टियाँ तब तक रहती हैं जब तक आप उन्हें न हटाएँ।
- **डिवाइस अपडेट की प्रगति:** पूरी कतार की पट्टी, हर डिवाइस की पट्टी और चरण (डाउनलोड → कार्य → इंस्टॉलेशन → पुनः आरंभ)।
- **50 नकली विफलताएँ** (इंजन का गिरना, नेटवर्क कटना, समन्वयक की विफलता, खराब फ़ाइलें, रुका डाउनलोड…) – ठीक की गई त्रुटियाँ:
  - इंजन गिरने से अधूरा या बिना मान्य डेटा वाला उत्तर अब पूरा नहीं माना जाता – कार्य दूसरे डिवाइस पर जारी रहता है;
  - अज्ञात मॉडल अब अनुरोध को अटकाता नहीं – झुंड तुरंत “auto” मॉडल का उपयोग करता है (सख्त मोड: त्रुटि 404);
  - खराब सेटिंग फ़ाइल अब शुरुआत नहीं रोकती – ऐप अंतिम सही प्रति पर लौट आता है;
  - समन्वयक न होने वाले डिवाइस से लॉगिन करने पर कभी-कभी तुरंत लॉगआउट हो जाता था – अब सत्र तुरंत काम करता है और प्रयास सीमा वास्तविक क्लाइंट पते पर गिनी जाती है;
  - चलते समय झुंड से हटाया गया डिवाइस बाहर अटकने के बजाय अपने आप लौट आता है;
  - एक ही फ़ाइल अब एक साथ कई बार डाउनलोड नहीं होती, और मॉडल लाना अब अनंत प्रतीक्षा नहीं करता;
  - सीमा से बाहर की सेटिंग (जैसे RAM 500 %, ऋणात्मक थ्रेड संख्या) ठीक कर दी जाती हैं।
- Go 1.26 से बनाया गया (सुरक्षा सुधार); **macOS 12 या नया**।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Seguridad, lista de descargas, progreso de actualización, resistencia a fallos
- **Vulnerabilidad crítica corregida:** un sitio web abierto en un navegador de un dispositivo del enjambre podía enviar órdenes al panel (CSRF) y ejecutar cualquier programa, o leer la clave del enjambre (DNS rebinding). Ahora se bloquean las solicitudes de otros sitios y los derechos de «este dispositivo» solo funcionan en 127.0.0.1/localhost.
- Los archivos HTML/SVG abiertos en la vista previa quedan aislados: no pueden acceder al panel.
- Cambiar los programas de las herramientas, las carpetas, las rutas del motor y el sitio web requiere el rol de administrador (un operador ya no puede ejecutar cualquier programa).
- Cabeceras de seguridad del panel, inicio de sesión reforzado, límites de tiempo de los servidores, los archivos ocultos del sitio web ya no se sirven. Informe (en polaco): [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md).
- **Lista de descargas en la pestaña Modelos:** ✕ junto a cada entrada finalizada y «🧹 Limpiar finalizadas»: quitar solo la entrada o la entrada junto con el archivo descargado. Las entradas terminadas se ocultan solas (ajuste: tras 1 h, 24 h, 7 días o nunca); las fallidas se quedan hasta que las quites.
- **Progreso de actualización de dispositivos:** barra de toda la cola, barra de cada dispositivo y pasos (descarga → tareas → instalación → reinicio).
- **50 fallos simulados** (motor que se cae, red cortada, caída del coordinador, archivos dañados, descarga interrumpida…) – errores corregidos:
  - una respuesta cortada por la caída del motor o sin datos válidos ya no se da por terminada: la tarea se reanuda en otro dispositivo;
  - un modelo desconocido ya no bloquea la consulta: el enjambre usa enseguida el modelo «auto» (modo estricto: error 404);
  - un archivo de ajustes dañado no impide el arranque: la aplicación vuelve a la última copia buena;
  - iniciar sesión a través de un dispositivo que no es el coordinador a veces cerraba la sesión al instante; ahora la sesión funciona de inmediato y el límite de intentos cuenta la dirección real del cliente;
  - un dispositivo quitado del enjambre mientras funcionaba vuelve solo en lugar de quedarse fuera;
  - el mismo archivo ya no se descarga varias veces a la vez y traer un modelo ya no espera para siempre;
  - los ajustes fuera de rango (p. ej. RAM 500 %, número de hilos negativo) se corrigen.
- Compilado con Go 1.26 (correcciones de seguridad); **macOS 12 o posterior**.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Sécurité, liste des téléchargements, progression des mises à jour, résistance aux pannes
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


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Безпека, список завантажень, поступ оновлення, стійкість до збоїв
- **Виправлено критичну вразливість:** вебсайт, відкритий у браузері на пристрої рою, міг надсилати команди панелі (CSRF) і запускати будь-яку програму або прочитати ключ рою (DNS rebinding). Тепер запити з інших сайтів блокуються, а права «цього пристрою» діють лише за адресою 127.0.0.1/localhost.
- Файли HTML/SVG, відкриті в попередньому перегляді, ізольовані – не мають доступу до панелі.
- Зміна програм інструментів, тек, шляхів рушія та вебсайту потребує ролі адміністратора (оператор більше не може запустити будь-яку програму).
- Захисні заголовки панелі, надійніший вхід, обмеження часу серверів, приховані файли вебсайту більше не віддаються. Звіт (польською): [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md).
- **Список завантажень на вкладці Моделі:** ✕ біля кожного завершеного запису та «🧹 Очистити завершені» – прибрати лише запис або запис разом із завантаженим файлом. Завершені записи ховаються самі (налаштування: через 1 год, 24 год, 7 днів або ніколи); невдалі залишаються, доки їх не приберете.
- **Поступ оновлення пристроїв:** смуга всієї черги, смуга кожного пристрою та етапи (завантаження → завдання → встановлення → перезапуск).
- **50 змодельованих збоїв** (падіння рушія, обрив мережі, збій координатора, пошкоджені файли, перерване завантаження…) – виправлені помилки:
  - відповідь, обірвана падінням рушія або без коректних даних, більше не вважається готовою – завдання продовжується на іншому пристрої;
  - невідома модель більше не підвішує запит – рій одразу використовує модель «auto» (у суворому режимі: помилка 404);
  - пошкоджений файл налаштувань не блокує запуск – застосунок повертається до останньої справної копії;
  - вхід через пристрій, що не є координатором, іноді одразу розлогінював – тепер сесія діє одразу, а ліміт спроб рахує справжню адресу клієнта;
  - пристрій, прибраний з рою під час роботи, повертається сам, а не залишається поза роєм;
  - той самий файл більше не завантажується кілька разів одночасно, а підтягування моделі не чекає безкінечно;
  - значення поза межами в налаштуваннях (напр. RAM 500 %, від’ємна кількість потоків) виправляються.
- Збірка на Go 1.26 (виправлення безпеки); **macOS 12 або новіший**.


</details>

## Commity od v0.7.1-beta.50

- Download list management, update progress, fixes from 50 failure simulations (WIP before push) (ff7ebe2)
- CI: build with Go 1.26 (supported, security fixes); macOS 12 minimum (042e0cb)
- gofmt security tests (10ffba0)
- Security: block cross-site requests (CSRF) and DNS rebinding, sandbox active files, admin-only dangerous settings (1b8c11a)
- Changelog: panel text wrapping and badge translation (904b273)
- Panel: translate the forced-limits badge, proper plural forms for eased steps (b2d01f8)
- Panel: wrap long descriptions in badges, pills, details and buttons (07b8ba8)

Pełna lista zmian (`v0.7.1-beta.50...v0.7.1-beta.52`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.51

- Tytuł: I am THE SWARM v0.7.1 beta 51
- Opublikowano: 2026-12-10T02:04:00Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-10 – Panel: zawijanie opisów
- Długie opisy, znaczki i etykiety stanu (np. „pauza: bateria…”, „wymuszone limity · złagodzone o…”) zawijają się do kolejnego wiersza zamiast wychodzić poza kartę; przyciski mieszczą się na wąskim ekranie.
- Znaczek „⚠ wymuszone limity” i dopisek o złagodzeniu są przetłumaczone na wszystkie języki panelu, z poprawną odmianą liczby kroków.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Panel: wrapping descriptions
- Long descriptions, badges and status labels (e.g. “paused: battery…”, “forced limits · eased by…”) wrap to the next line instead of going outside the card; buttons fit on narrow screens.
- The “⚠ forced limits” badge and the note about easing are translated into all panel languages, with correct plural forms for the number of steps.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – 面板：描述自动换行
- 较长的描述、标记和状态标签（例如“暂停：电量…”、“强制限制 · 已放宽…”）会换到下一行，不再超出卡片；按钮在窄屏上也能完整显示。
- “⚠ 强制限制”标记及放宽说明已翻译为面板的所有语言，并能正确显示步数。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – पैनल: विवरण का पंक्ति-लपेटन
- लंबे विवरण, चिह्न और स्थिति लेबल (जैसे “रुका: बैटरी…”, “बलपूर्वक सीमाएँ · नरम किया गया…”) कार्ड से बाहर जाने के बजाय अगली पंक्ति में चले जाते हैं; बटन संकरी स्क्रीन पर भी समा जाते हैं।
- “⚠ बलपूर्वक सीमाएँ” चिह्न और नरम करने की टिप्पणी पैनल की सभी भाषाओं में अनूदित है, चरणों की संख्या के सही रूप के साथ।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Panel: ajuste de las descripciones
- Las descripciones, distintivos y etiquetas de estado largos (p. ej. «pausa: batería…», «límites forzados · suavizado en…») pasan a la línea siguiente en lugar de salirse de la tarjeta; los botones caben en pantallas estrechas.
- El distintivo «⚠ límites forzados» y la nota sobre la suavización están traducidos a todos los idiomas del panel, con el plural correcto para el número de pasos.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Panneau : retour à la ligne des descriptions
- Les descriptions, badges et étiquettes d’état longs (p. ex. « pause : batterie… », « limites forcées · assoupli de… ») passent à la ligne au lieu de dépasser de la carte ; les boutons tiennent sur les écrans étroits.
- Le badge « ⚠ limites forcées » et la note sur l’assouplissement sont traduits dans toutes les langues du panneau, avec le bon pluriel pour le nombre d’étapes.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Панель: перенесення описів
- Довгі описи, позначки й мітки стану (напр. «пауза: батарея…», «примусові ліміти · послаблено на…») переносяться на наступний рядок, а не виходять за межі картки; кнопки вміщаються на вузьких екранах.
- Позначку «⚠ примусові ліміти» та примітку про послаблення перекладено всіма мовами панелі з правильними формами для кількості кроків.


</details>

## Commity od v0.7.1-beta.50

- Changelog: panel text wrapping and badge translation (904b273)
- Panel: translate the forced-limits badge, proper plural forms for eased steps (b2d01f8)
- Panel: wrap long descriptions in badges, pills, details and buttons (07b8ba8)

Pełna lista zmian (`v0.7.1-beta.50...v0.7.1-beta.51`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.50

- Tytuł: I am THE SWARM v0.7.1
- Opublikowano: 2026-12-10T01:38:50Z
- Kanał w chwili archiwizacji: stabilny

### Pierwotny opis wydania

✅ Wersja stabilna (zatwierdzona po testach).

## Co nowego

### 2026-12-10 – Szybsze generowanie odpowiedzi
- **Licznik tok/s**: pod każdą odpowiedzią i w szczegółach zadania widać, ile tokenów na sekundę wygenerował model (i jak szybko przeczytał pytanie).
- **Pamięć kontekstu w 8 bitach** (KV cache q8_0 z flash attention): o połowę mniej RAM na rozmowę, szybsze długie rozmowy i większy kontekst w tej samej pamięci. Do wyboru w ustawieniach urządzenia: 8 bitów (domyślnie), 16 albo 4 bity.
- **Kolejne pytanie nie czyta od nowa całej rozmowy** – silnik używa ponownie już przetworzonej części (prompt cache).
- **Dekodowanie spekulatywne**: gdy na urządzeniu jest mały model z tej samej rodziny (np. Qwen2.5 0.5B obok Qwen2.5 7B), podpowiada on kilka słów naprzód, a duży sprawdza je naraz. Rój dobiera go sam (zgodny słownik, wystarczająca pamięć); pod odpowiedzią widać, ile podpowiedzi trafiło. Można wyłączyć w ustawieniach.
- **Bezpieczny powrót**: jeśli silnik nie przyjmie któregoś przyspieszenia, model uruchamia się jeszcze raz bez niego.
- **Wątki tylko na szybkich rdzeniach** na telefonach i procesorach z rdzeniami wydajnymi i oszczędnymi.
- **Modele MoE** w katalogu: Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B – wiedza dużego modelu przy szybkości małego. Oznaczenie „MoE” na liście modeli.
- **Modele pomocnicze** w katalogu: Qwen2.5 0.5B i Llama 3.2 1B.
- **„auto” omija za wolne modele**: gdy jest szybszy wybór, rój nie wybiera modelu, który na danym urządzeniu dawałby poniżej 2 tok/s (np. wybierze MoE zamiast dużego gęstego modelu).


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Faster answers
- **tok/s meter**: every answer and the job details show how many tokens per second the model generated (and how fast it read the prompt).
- **8-bit context memory** (q8_0 KV cache with flash attention): half the RAM per conversation, faster long conversations and a bigger context in the same memory. Selectable in the device settings: 8 bits (default), 16 or 4 bits.
- **The next question does not re-read the whole conversation** – the engine reuses the part already processed (prompt cache).
- **Speculative decoding**: when the device has a small model of the same family (e.g. Qwen2.5 0.5B next to Qwen2.5 7B), it suggests a few words ahead and the big model checks them at once. The swarm picks it by itself (compatible vocabulary, enough memory); the answer shows how many suggestions hit. Can be turned off in the settings.
- **Safe fallback**: if the engine rejects one of the speed-ups, the model is started again without it.
- **Threads only on fast cores** on phones and CPUs with performance and efficiency cores.
- **MoE models** in the catalog: Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B – the knowledge of a big model at the speed of a small one. “MoE” badge in the model list.
- **Draft models** in the catalog: Qwen2.5 0.5B and Llama 3.2 1B.
- **“auto” skips models that are too slow**: when there is a faster choice, the swarm does not pick a model that would give less than 2 tok/s on a device (e.g. it picks a MoE over a big dense model).


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – 更快的回答
- **tok/s 计数**：每条回答下方和任务详情中都会显示模型每秒生成了多少个 token（以及读取提问的速度）。
- **8 位上下文内存**（q8_0 KV cache + flash attention）：每段对话的内存减半，长对话更快，同样内存可容纳更长上下文。可在设备设置中选择：8 位（默认）、16 位或 4 位。
- **下一个问题不再重新读取整个对话**——引擎会复用已处理的部分（prompt cache）。
- **推测解码**：当设备上有同系列的小模型（例如 Qwen2.5 7B 旁边的 Qwen2.5 0.5B）时，它会提前给出几个词，大模型一次性校验。蜂群会自动选用（词表兼容、内存足够）；回答下方显示有多少建议被采纳。可在设置中关闭。
- **安全回退**：如果引擎不接受某项加速，会在不使用该项的情况下重新启动模型。
- **只在高性能核心上运行线程**：适用于具有高性能核心和节能核心的手机和处理器。
- 目录中新增 **MoE 模型**：Qwen3 30B A3B Instruct 2507、gpt-oss 20B、LFM2.5 8B A1B——大模型的知识，小模型的速度。模型列表中带有“MoE”标记。
- 目录中新增**辅助模型**：Qwen2.5 0.5B 和 Llama 3.2 1B。
- **“auto” 会跳过太慢的模型**：如果有更快的选择，蜂群不会选用在该设备上低于 2 tok/s 的模型（例如优先选择 MoE 而不是大型稠密模型）。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – तेज़ उत्तर
- **tok/s मीटर**: हर उत्तर के नीचे और कार्य के विवरण में दिखता है कि मॉडल ने प्रति सेकंड कितने टोकन बनाए (और प्रश्न कितनी तेज़ी से पढ़ा)।
- **8 बिट संदर्भ मेमोरी** (flash attention के साथ q8_0 KV cache): हर बातचीत के लिए आधी RAM, लंबी बातचीत तेज़ और उसी मेमोरी में बड़ा संदर्भ। डिवाइस सेटिंग में चुनें: 8 बिट (डिफ़ॉल्ट), 16 या 4 बिट।
- **अगला प्रश्न पूरी बातचीत दोबारा नहीं पढ़ता** – इंजन पहले से संसाधित हिस्से को फिर से उपयोग करता है (prompt cache)।
- **Speculative decoding**: जब डिवाइस पर उसी परिवार का छोटा मॉडल हो (जैसे Qwen2.5 7B के साथ Qwen2.5 0.5B), तो वह कुछ शब्द आगे सुझाता है और बड़ा मॉडल उन्हें एक साथ जाँचता है। झुंड इसे अपने आप चुनता है (संगत शब्दावली, पर्याप्त मेमोरी); उत्तर के नीचे दिखता है कि कितने सुझाव सही निकले। सेटिंग में बंद किया जा सकता है।
- **सुरक्षित वापसी**: अगर इंजन कोई गति-वृद्धि अस्वीकार करता है, तो मॉडल उसके बिना फिर से शुरू होता है।
- **थ्रेड केवल तेज़ कोर पर**: प्रदर्शन और ऊर्जा-बचत कोर वाले फ़ोन और प्रोसेसर पर।
- कैटलॉग में **MoE मॉडल**: Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B – बड़े मॉडल का ज्ञान, छोटे मॉडल की गति। मॉडल सूची में “MoE” चिह्न।
- कैटलॉग में **सहायक मॉडल**: Qwen2.5 0.5B और Llama 3.2 1B।
- **“auto” बहुत धीमे मॉडल छोड़ देता है**: तेज़ विकल्प होने पर झुंड ऐसा मॉडल नहीं चुनता जो किसी डिवाइस पर 2 tok/s से कम दे (जैसे बड़े dense मॉडल के बजाय MoE चुनता है)।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Respuestas más rápidas
- **Contador tok/s**: cada respuesta y los detalles de la tarea muestran cuántos tokens por segundo generó el modelo (y lo rápido que leyó la consulta).
- **Memoria de contexto de 8 bits** (KV cache q8_0 con flash attention): la mitad de RAM por conversación, conversaciones largas más rápidas y más contexto en la misma memoria. Se elige en los ajustes del dispositivo: 8 bits (por defecto), 16 o 4 bits.
- **La siguiente pregunta no vuelve a leer toda la conversación**: el motor reutiliza la parte ya procesada (prompt cache).
- **Decodificación especulativa**: si el dispositivo tiene un modelo pequeño de la misma familia (p. ej. Qwen2.5 0.5B junto a Qwen2.5 7B), este propone unas palabras por adelantado y el grande las comprueba de una vez. El enjambre lo elige solo (vocabulario compatible, memoria suficiente); bajo la respuesta se ve cuántas propuestas acertaron. Se puede desactivar en los ajustes.
- **Vuelta atrás segura**: si el motor rechaza alguna aceleración, el modelo se vuelve a iniciar sin ella.
- **Hilos solo en núcleos rápidos** en teléfonos y procesadores con núcleos de rendimiento y de bajo consumo.
- **Modelos MoE** en el catálogo: Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B: el conocimiento de un modelo grande con la velocidad de uno pequeño. Distintivo «MoE» en la lista de modelos.
- **Modelos auxiliares** en el catálogo: Qwen2.5 0.5B y Llama 3.2 1B.
- **«auto» omite los modelos demasiado lentos**: si hay una opción más rápida, el enjambre no elige un modelo que daría menos de 2 tok/s en un dispositivo (p. ej. elige un MoE en lugar de un gran modelo denso).


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Réponses plus rapides
- **Compteur tok/s** : chaque réponse et les détails de la tâche indiquent combien de tokens par seconde le modèle a générés (et à quelle vitesse il a lu la requête).
- **Mémoire de contexte en 8 bits** (KV cache q8_0 avec flash attention) : moitié moins de RAM par conversation, longues conversations plus rapides et plus de contexte dans la même mémoire. Au choix dans les réglages de l’appareil : 8 bits (par défaut), 16 ou 4 bits.
- **La question suivante ne relit pas toute la conversation** – le moteur réutilise la partie déjà traitée (prompt cache).
- **Décodage spéculatif** : si l’appareil possède un petit modèle de la même famille (p. ex. Qwen2.5 0.5B à côté de Qwen2.5 7B), celui-ci propose quelques mots d’avance et le grand les vérifie d’un coup. L’essaim le choisit lui-même (vocabulaire compatible, mémoire suffisante) ; la réponse indique combien de propositions étaient justes. Désactivable dans les réglages.
- **Retour en arrière sûr** : si le moteur refuse une accélération, le modèle est relancé sans elle.
- **Threads uniquement sur les cœurs rapides** des téléphones et processeurs à cœurs performants et économes.
- **Modèles MoE** dans le catalogue : Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B – les connaissances d’un grand modèle à la vitesse d’un petit. Badge « MoE » dans la liste des modèles.
- **Modèles auxiliaires** dans le catalogue : Qwen2.5 0.5B et Llama 3.2 1B.
- **« auto » écarte les modèles trop lents** : s’il existe un choix plus rapide, l’essaim ne choisit pas un modèle qui donnerait moins de 2 tok/s sur un appareil (p. ex. il préfère un MoE à un gros modèle dense).


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Швидші відповіді
- **Лічильник tok/s**: під кожною відповіддю та в подробицях завдання видно, скільки токенів за секунду згенерувала модель (і як швидко прочитала запит).
- **Пам’ять контексту у 8 бітах** (KV cache q8_0 з flash attention): удвічі менше RAM на розмову, швидші довгі розмови й більший контекст у тій самій пам’яті. Вибір у налаштуваннях пристрою: 8 біт (типово), 16 або 4 біти.
- **Наступне запитання не перечитує всю розмову** – рушій повторно використовує вже оброблену частину (prompt cache).
- **Спекулятивне декодування**: коли на пристрої є мала модель тієї самої родини (напр. Qwen2.5 0.5B поруч із Qwen2.5 7B), вона підказує кілька слів наперед, а велика перевіряє їх разом. Рій добирає її сам (сумісний словник, достатньо пам’яті); під відповіддю видно, скільки підказок влучило. Можна вимкнути в налаштуваннях.
- **Безпечний відкат**: якщо рушій не прийме якогось пришвидшення, модель запускається ще раз без нього.
- **Потоки лише на швидких ядрах** на телефонах і процесорах з продуктивними та енергоощадними ядрами.
- **Моделі MoE** в каталозі: Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B – знання великої моделі зі швидкістю малої. Позначка «MoE» у списку моделей.
- **Допоміжні моделі** в каталозі: Qwen2.5 0.5B і Llama 3.2 1B.
- **«auto» оминає надто повільні моделі**: якщо є швидший вибір, рій не обирає модель, що на пристрої давала б менше ніж 2 tok/s (напр. обере MoE замість великої щільної моделі).


</details>

## Commity od v0.7.1-beta.49

- Faster generation: tok/s meter, 8-bit KV cache, prompt cache reuse, speculative decoding, MoE models (b3032dc)

Pełna lista zmian (`v0.7.1-beta.49...v0.7.1-beta.50`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.49

- Tytuł: I am THE SWARM v0.7.1 beta 49
- Opublikowano: 2026-12-10T00:22:52Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego

### 2026-12-10 – Windows: instalator i panel w przeglądarce
- **Instalator `setup.exe`** dla Windows (x64, ARM64, x86): bez uprawnień administratora, skrót w menu Start, do wyboru skrót na pulpicie i autostart, odinstalowanie w Ustawieniach → Aplikacje. Dane roju zostają na dysku. Wersja przenośna (ZIP) nadal jest dostępna.
- **Panel roju otwiera się w domyślnej przeglądarce** zamiast w osobnym oknie. Aplikacja działa w tle jako ikona w zasobniku: dwuklik otwiera panel, prawy przycisk – menu.
- Aplikacja Windows nie potrzebuje już Microsoft Edge WebView2.
- W Ustawieniach → Aplikacje widać aktualną wersję także po aktualizacji z roju.
- Opis każdego wydania zawiera historię zmian i listę commitów od poprzedniego wydania.


<details>
<summary>🇬🇧 English</summary>

### 2026-12-10 – Windows: installer and the panel in the browser
- **`setup.exe` installer** for Windows (x64, ARM64, x86): no administrator rights, Start menu shortcut, optional desktop shortcut and autostart, uninstall in Settings → Apps. Swarm data stays on the disk. The portable version (ZIP) is still available.
- **The swarm panel opens in the default browser** instead of a separate window. The app runs in the background as a tray icon: double-click opens the panel, right-click shows the menu.
- The Windows app no longer needs Microsoft Edge WebView2.
- Settings → Apps shows the current version also after an update from the swarm.
- Every release description includes the changelog and the list of commits since the previous release.


</details>

<details>
<summary>🇨🇳 中文</summary>

### 2026-12-10 – Windows：安装程序，面板在浏览器中打开
- 适用于 Windows（x64、ARM64、x86）的 **`setup.exe` 安装程序**：无需管理员权限，开始菜单快捷方式，可选桌面快捷方式和开机自启，可在 设置 → 应用 中卸载。蜂群数据保留在磁盘上。便携版（ZIP）仍然提供。
- **蜂群面板在默认浏览器中打开**，不再使用单独的窗口。应用以托盘图标的形式在后台运行：双击打开面板，右键显示菜单。
- Windows 应用不再需要 Microsoft Edge WebView2。
- 通过蜂群更新后，设置 → 应用 中也会显示当前版本。
- 每个版本的说明都包含更新日志和自上一版本以来的提交列表。


</details>

<details>
<summary>🇮🇳 हिन्दी</summary>

### 2026-12-10 – Windows: इंस्टॉलर और ब्राउज़र में पैनल
- Windows (x64, ARM64, x86) के लिए **`setup.exe` इंस्टॉलर**: व्यवस्थापक अधिकारों के बिना, Start मेनू शॉर्टकट, वैकल्पिक डेस्कटॉप शॉर्टकट और ऑटोस्टार्ट, सेटिंग्स → ऐप्स में अनइंस्टॉल। स्वार्म का डेटा डिस्क पर रहता है। पोर्टेबल संस्करण (ZIP) अब भी उपलब्ध है।
- **स्वार्म पैनल डिफ़ॉल्ट ब्राउज़र में खुलता है**, अलग विंडो में नहीं। ऐप पृष्ठभूमि में ट्रे आइकन के रूप में चलता है: डबल-क्लिक से पैनल, राइट-क्लिक से मेनू।
- Windows ऐप को अब Microsoft Edge WebView2 की ज़रूरत नहीं।
- स्वार्म से अपडेट के बाद भी सेटिंग्स → ऐप्स में मौजूदा संस्करण दिखता है।
- हर रिलीज़ के विवरण में बदलावों का इतिहास और पिछली रिलीज़ के बाद के कमिट की सूची होती है।


</details>

<details>
<summary>🇪🇸 Español</summary>

### 2026-12-10 – Windows: instalador y panel en el navegador
- **Instalador `setup.exe`** para Windows (x64, ARM64, x86): sin permisos de administrador, acceso directo en el menú Inicio, acceso en el escritorio e inicio automático opcionales, desinstalación en Configuración → Aplicaciones. Los datos del enjambre se quedan en el disco. La versión portátil (ZIP) sigue disponible.
- **El panel del enjambre se abre en el navegador predeterminado** en lugar de en una ventana aparte. La aplicación funciona en segundo plano como icono en la bandeja: doble clic abre el panel, clic derecho muestra el menú.
- La aplicación de Windows ya no necesita Microsoft Edge WebView2.
- Configuración → Aplicaciones muestra la versión actual también tras una actualización desde el enjambre.
- La descripción de cada versión incluye el historial de cambios y la lista de commits desde la versión anterior.


</details>

<details>
<summary>🇫🇷 Français</summary>

### 2026-12-10 – Windows : installateur et panneau dans le navigateur
- **Installateur `setup.exe`** pour Windows (x64, ARM64, x86) : sans droits d'administrateur, raccourci dans le menu Démarrer, raccourci sur le bureau et démarrage automatique au choix, désinstallation dans Paramètres → Applications. Les données de l'essaim restent sur le disque. La version portable (ZIP) reste disponible.
- **Le panneau de l'essaim s'ouvre dans le navigateur par défaut** au lieu d'une fenêtre séparée. L'application tourne en arrière-plan sous forme d'icône dans la zone de notification : double-clic pour ouvrir le panneau, clic droit pour le menu.
- L'application Windows n'a plus besoin de Microsoft Edge WebView2.
- Paramètres → Applications affiche la version actuelle, même après une mise à jour par l'essaim.
- La description de chaque version contient le journal des modifications et la liste des commits depuis la version précédente.


</details>

<details>
<summary>🇺🇦 Українська</summary>

### 2026-12-10 – Windows: інсталятор і панель у браузері
- **Інсталятор `setup.exe`** для Windows (x64, ARM64, x86): без прав адміністратора, ярлик у меню «Пуск», за бажанням ярлик на робочому столі й автозапуск, видалення в Параметри → Застосунки. Дані рою залишаються на диску. Портативна версія (ZIP) і далі доступна.
- **Панель рою відкривається в типовому браузері** замість окремого вікна. Застосунок працює у фоні як значок у системному лотку: подвійне клацання відкриває панель, права кнопка – меню.
- Застосунку Windows більше не потрібен Microsoft Edge WebView2.
- Параметри → Застосунки показують актуальну версію й після оновлення з рою.
- Опис кожного випуску містить історію змін і список комітів від попереднього випуску.


</details>

## Commity od v0.7.1-beta.48

- Changelog in 7 languages, added to every release description (8d7c902)
- Windows: panel in the default browser, tray-only app, installer (setup.exe) (96a061b)

Pełna lista zmian (`v0.7.1-beta.48...v0.7.1-beta.49`) · [CHANGELOG.md](../CHANGELOG.md)

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11 – instalator:** `IamTheSwarm-windows-x64-setup.exe`, `-arm64-setup.exe` (Snapdragon), `-x86-setup.exe` (32-bit) – bez uprawnień administratora; menu Start, autostart, odinstalowanie w Ustawieniach. Panel otwiera się w przeglądarce, aplikacja działa jako ikona w zasobniku.
- **Windows – wersja przenośna:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip`, `-x86.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.48

- Tytuł: I am THE SWARM v0.7.1 beta 48
- Opublikowano: 2026-12-09T23:06:33Z
- Kanał w chwili archiwizacji: beta

### Pierwotny opis wydania

⚠️ **Wersja beta / Beta version / Versión beta / Version bêta / Бета-версія / 测试版 / बीटा संस्करण**

🇵🇱 [Polski](#pl) · 🇬🇧 [English](#en) · 🇨🇳 [中文](#zh) · 🇮🇳 [हिन्दी](#hi) · 🇪🇸 [Español](#es) · 🇫🇷 [Français](#fr) · 🇺🇦 [Українська](#uk)

<details open>
<summary><b id="pl">🇵🇱 Polski</b></summary>

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Co nowego w tej becie

**Szybsza praca roju (bez zmiany działania)**
- **Harmonogram** przydziela zadania ok. 24× szybciej: jedna runda dla 8 urządzeń i 400 zadań trwa 0,07 ms zamiast 1,72 ms. Zajętość urządzeń jest liczona raz na rundę, a nie przy każdym porównaniu.
- **Panel WWW** przy odświeżaniu co 1,5 s zmienia tylko to, co faktycznie się zmieniło. Zakładki Zadania, Pliki i Urządzenia nie są już przerysowywane bez potrzeby, więc kliknięte pola i rozwinięte elementy nie skaczą.
- **Czat:** długie odpowiedzi są składane szybciej, bez spowolnienia przy tysiącach tokenów.
- **Narzędzia sieciowe:** ping sprawdza cztery porty naraz (najwyżej 2 s zamiast 8 s).
- **Konta i status w zasobniku:** mniej obliczeń przy każdym odświeżeniu.

**Poprawki**
- Pasek stanu roju („Klaster sprawny…”) mógł zasłonić pasek z informacją o aktualizacji. Już nie zasłania.
- Usunięty błąd współbieżności w kodzie czatu.

**Dla programistów**
- Długie funkcje rdzenia podzielone na mniejsze: wybór urządzenia, API czatu, ustawienia urządzenia, konta, uruchamianie narzędzi, wyszukiwanie w internecie.
- Nowe testy: 3000 zapisanych sytuacji harmonogramu sprawdzają, czy decyzje roju się nie zmieniły, plus test wydajności.

## Wcześniej (beta 47)
- Rój skupia się na AI. Usunięte zostały **usługi w kontenerach** (Jellyfin, torrenty, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, tunel Cloudflare) razem z instalacją Podmana, Dockera i cloudflared, a także **udziały plików (NAS)**.
- Zostały: czat, modele, klaster modeli, pamięć i douczanie, wyszukiwanie w internecie, API, narzędzia AI, pliki wyników, strona WWW z GitHuba, rutyny AI i narzędzia sieciowe.
- Kontenery uruchomione przez starsze wersje działają dalej – zatrzymasz je Podmanem lub Dockerem.
- Panel przetłumaczony w całości na angielski, hiszpański, francuski, ukraiński, chiński i hindi.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- **Same rdzenie `swarm-<system>-<procesor>`** (dla zaawansowanych): program roju z panelem WWW, bez instalatora i bez silnika modeli. Rój używa ich do szybkich aktualizacji (ok. 10 MB zamiast całego pakietu). Możesz je też uruchomić ręcznie na nietypowym sprzęcie (FreeBSD, Raspberry Pi 32-bit, RISC-V, serwer bez ekranu): `./swarm-linux-arm64`, panel pod `http://127.0.0.1:7700`. Oznaczenia: `amd64` – zwykły PC 64-bit, `arm64` – telefony, nowe Maki, Raspberry Pi 4/5, `arm` – Raspberry Pi 32-bit, `386` – stary PC 32-bit, `riscv64` – płytki RISC-V, `darwin` – macOS.

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

</details>

<details>
<summary><b id="en">🇬🇧 English</b></summary>

⚠️ **Beta version** – for testing. After testing: Actions → „Zatwierdź betę” (approve the beta).

## What's new in this beta

**A faster swarm (same behaviour)**
- **Scheduler** assigns jobs about 24× faster: one round for 8 devices and 400 jobs takes 0.07 ms instead of 1.72 ms. Device load is counted once per round, not at every comparison.
- **Web panel** changes only what actually changed on its 1.5 s refresh. The Jobs, Files and Devices tabs are no longer redrawn needlessly, so clicked fields and expanded items don't jump.
- **Chat:** long answers are assembled faster, with no slowdown at thousands of tokens.
- **Network tools:** ping checks four ports at once (2 s at most instead of 8 s).
- **Accounts and tray status:** less work on every refresh.

**Fixes**
- The swarm status bar („Cluster healthy…”) could cover the update bar. It no longer does.
- Fixed a concurrency bug in the chat code.

**For developers**
- Long core functions split into smaller ones: device selection, chat API, device settings, accounts, running tools, web search.
- New tests: 3000 recorded scheduler situations check that the swarm's decisions did not change, plus a performance benchmark.

## Earlier (beta 47)
- The swarm focuses on AI. **Container services** (Jellyfin, torrents, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, Cloudflare tunnel) were removed together with installing Podman, Docker and cloudflared, as were **file shares (NAS)**.
- Kept: chat, models, model cluster, memory and fine-tuning, web search, API, AI tools, result files, website from GitHub, AI routines and network tools.
- Containers started by older versions keep running – stop them with Podman or Docker.
- The panel is fully translated into English, Spanish, French, Ukrainian, Chinese and Hindi.

## Downloads
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (most phones), `-armv7.apk` (older 32-bit), `-x86_64.apk` (Chromebooks, emulators), `-universal.apk` (all in one)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – unzip and run `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Other Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – unpack and run `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – first launch: right-click → Open
- **Bare cores `swarm-<system>-<cpu>`** (advanced): the swarm program with its web panel, without an installer and without the model engine. The swarm uses them for quick updates (about 10 MB instead of the whole package). You can also run them by hand on unusual hardware (FreeBSD, 32-bit Raspberry Pi, RISC-V, headless server): `./swarm-linux-arm64`, panel at `http://127.0.0.1:7700`. Labels: `amd64` – ordinary 64-bit PC, `arm64` – phones, new Macs, Raspberry Pi 4/5, `arm` – 32-bit Raspberry Pi, `386` – old 32-bit PC, `riscv64` – RISC-V boards, `darwin` – macOS.

**Already have the app?** Update it from the swarm panel: *Devices → Updates* (one by one, without stopping the swarm).
Linux by hand: `sudo apt install ./iamtheswarm_*_amd64.deb` (replaces the previous version).

Guide: README.en.md

</details>

<details>
<summary><b id="zh">🇨🇳 中文</b></summary>

⚠️ **测试版** – 仅供测试。测试完成后：Actions → „Zatwierdź betę”（批准测试版）。

## 本测试版的新内容

**蜂群运行更快（行为不变）**
- **调度器**分配任务快约 24 倍：8 台设备、400 个任务的一轮调度只需 0.07 毫秒，原来是 1.72 毫秒。设备繁忙程度每轮只计算一次，而不是每次比较都计算。
- **网页面板**每 1.5 秒刷新时只更新真正变化的部分。任务、文件和设备选项卡不再无谓地重绘，点击过的字段和展开的项目不会跳动。
- **聊天：**长回答拼接更快，即使有数千个令牌也不会变慢。
- **网络工具：**ping 同时检查四个端口（最多 2 秒，原来是 8 秒）。
- **账户和托盘状态：**每次刷新的计算更少。

**修复**
- 蜂群状态栏（„集群状态良好…”）可能遮挡更新提示栏，现已修复。
- 修复了聊天代码中的并发错误。

**面向开发者**
- 核心中的长函数拆分为更小的函数：设备选择、聊天 API、设备设置、账户、运行工具、网络搜索。
- 新测试：3000 个记录下来的调度场景用于检查蜂群的决策没有改变，另有性能基准测试。

## 之前（测试版 47）
- 蜂群专注于 AI。已移除**容器服务**（Jellyfin、种子下载、Home Assistant、AdGuard、Syncthing、Vaultwarden、Immich、Cloudflare 隧道）以及 Podman、Docker 和 cloudflared 的安装，还移除了**文件共享（NAS）**。
- 保留：聊天、模型、模型集群、记忆和微调、网络搜索、API、AI 工具、结果文件、来自 GitHub 的网站、AI 例程和网络工具。
- 旧版本启动的容器会继续运行 – 可用 Podman 或 Docker 停止它们。
- 面板已完整翻译为英语、西班牙语、法语、乌克兰语、中文和印地语。

## 下载
- **Android 10+：** `IamTheSwarm-android-arm64.apk`（大多数手机）、`-armv7.apk`（较旧的 32 位）、`-x86_64.apk`（Chromebook、模拟器）、`-universal.apk`（全部合一）
- **Windows 10/11：** `IamTheSwarm-windows-x64.zip`、`-arm64.zip`（骁龙）、`-x86.zip`（32 位）– 解压后运行 `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS：** `iamtheswarm_*_amd64.deb`、`_arm64.deb`、`_armhf.deb`、`_i386.deb`、`_riscv64.deb`
- **Fedora/openSUSE：** `iamtheswarm-*.x86_64.rpm`、`.aarch64.rpm`
- **其他 Linux：** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – 解压后运行 `./install.sh`
- **macOS 11+：** `IamTheSwarm-macos-arm64.zip`（Apple 芯片）、`-x64.zip`（Intel）– 首次启动：右键 → 打开
- **独立核心 `swarm-<系统>-<处理器>`**（高级用户）：带网页面板的蜂群程序，不含安装程序和模型引擎。蜂群用它们进行快速更新（约 10 MB，而不是整个安装包）。也可以在特殊硬件上手动运行（FreeBSD、32 位 Raspberry Pi、RISC-V、无显示器的服务器）：`./swarm-linux-arm64`，面板地址 `http://127.0.0.1:7700`。标记含义：`amd64` – 普通 64 位电脑，`arm64` – 手机、新款 Mac、Raspberry Pi 4/5，`arm` – 32 位 Raspberry Pi，`386` – 旧的 32 位电脑，`riscv64` – RISC-V 开发板，`darwin` – macOS。

**已经安装了应用？** 在蜂群面板中更新：*设备 → 更新*（逐台进行，不会停止蜂群）。
Linux 手动更新：`sudo apt install ./iamtheswarm_*_amd64.deb`（替换旧版本）。

说明：README.zh.md

</details>

<details>
<summary><b id="hi">🇮🇳 हिन्दी</b></summary>

⚠️ **बीटा संस्करण** – परीक्षण के लिए। परीक्षण के बाद: Actions → „Zatwierdź betę” (बीटा स्वीकृत करें)।

## इस बीटा में नया क्या है

**तेज़ स्वार्म (व्यवहार वही)**
- **शेड्यूलर** कार्य लगभग 24× तेज़ी से बाँटता है: 8 डिवाइस और 400 कार्यों का एक चक्र 1.72 ms के बजाय 0.07 ms में होता है। डिवाइसों की व्यस्तता हर तुलना पर नहीं, बल्कि प्रति चक्र एक बार गिनी जाती है।
- **वेब पैनल** हर 1.5 सेकंड के रिफ़्रेश पर केवल वही बदलता है जो सचमुच बदला है। कार्य, फ़ाइलें और डिवाइस टैब अब बेवजह दोबारा नहीं बनते, इसलिए क्लिक किए गए फ़ील्ड और खुले हुए आइटम नहीं उछलते।
- **चैट:** लंबे उत्तर तेज़ी से जुड़ते हैं, हज़ारों टोकन पर भी धीमापन नहीं।
- **नेटवर्क टूल:** ping चार पोर्ट एक साथ जाँचता है (8 सेकंड के बजाय अधिकतम 2 सेकंड)।
- **खाते और ट्रे की स्थिति:** हर रिफ़्रेश पर कम गणना।

**सुधार**
- स्वार्म की स्थिति पट्टी („क्लस्टर स्वस्थ है…”) अपडेट वाली पट्टी को ढक सकती थी। अब ऐसा नहीं होता।
- चैट कोड में समवर्तिता (concurrency) की त्रुटि ठीक की गई।

**डेवलपर्स के लिए**
- कोर के लंबे फ़ंक्शन छोटे फ़ंक्शनों में बाँटे गए: डिवाइस चयन, चैट API, डिवाइस सेटिंग्स, खाते, टूल चलाना, इंटरनेट खोज।
- नए परीक्षण: शेड्यूलर की 3000 रिकॉर्ड की गई स्थितियाँ जाँचती हैं कि स्वार्म के निर्णय नहीं बदले, साथ में प्रदर्शन परीक्षण।

## पहले (बीटा 47)
- स्वार्म AI पर केंद्रित है। **कंटेनर सेवाएँ** (Jellyfin, टोरेंट, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, Cloudflare टनल) Podman, Docker और cloudflared की इंस्टॉलेशन के साथ हटा दी गईं, साथ ही **फ़ाइल साझाकरण (NAS)** भी।
- बचे हैं: चैट, मॉडल, मॉडल क्लस्टर, मेमोरी और फ़ाइन-ट्यूनिंग, इंटरनेट खोज, API, AI टूल, परिणाम फ़ाइलें, GitHub से वेबसाइट, AI रूटीन और नेटवर्क टूल।
- पुराने संस्करणों द्वारा शुरू किए गए कंटेनर चलते रहते हैं – उन्हें Podman या Docker से रोकें।
- पैनल का अंग्रेज़ी, स्पेनिश, फ़्रेंच, यूक्रेनी, चीनी और हिन्दी में पूरा अनुवाद।

## डाउनलोड
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (अधिकांश फ़ोन), `-armv7.apk` (पुराने 32-बिट), `-x86_64.apk` (Chromebook, एमुलेटर), `-universal.apk` (सब एक में)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-बिट) – अनपैक करें और `IamTheSwarm.exe` चलाएँ
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **अन्य Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – अनपैक करें और `./install.sh` चलाएँ
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – पहली बार: राइट-क्लिक → Open
- **केवल कोर `swarm-<सिस्टम>-<प्रोसेसर>`** (उन्नत उपयोगकर्ताओं के लिए): वेब पैनल वाला स्वार्म प्रोग्राम, बिना इंस्टॉलर और बिना मॉडल इंजन के। स्वार्म इनका उपयोग तेज़ अपडेट के लिए करता है (पूरे पैकेज के बजाय लगभग 10 MB)। आप इन्हें असामान्य हार्डवेयर पर हाथ से भी चला सकते हैं (FreeBSD, 32-बिट Raspberry Pi, RISC-V, बिना स्क्रीन वाला सर्वर): `./swarm-linux-arm64`, पैनल `http://127.0.0.1:7700` पर। चिह्न: `amd64` – सामान्य 64-बिट PC, `arm64` – फ़ोन, नए Mac, Raspberry Pi 4/5, `arm` – 32-बिट Raspberry Pi, `386` – पुराना 32-बिट PC, `riscv64` – RISC-V बोर्ड, `darwin` – macOS।

**ऐप पहले से है?** स्वार्म पैनल से अपडेट करें: *डिवाइस → अपडेट* (एक-एक करके, स्वार्म रोके बिना)।
Linux में हाथ से: `sudo apt install ./iamtheswarm_*_amd64.deb` (पिछला संस्करण बदल देता है)।

मार्गदर्शिका: README.hi.md

</details>

<details>
<summary><b id="es">🇪🇸 Español</b></summary>

⚠️ **Versión beta** – para pruebas. Después de probarla: Actions → „Zatwierdź betę” (aprobar la beta).

## Novedades de esta beta

**Un enjambre más rápido (mismo comportamiento)**
- **El planificador** asigna tareas unas 24 veces más rápido: una ronda para 8 dispositivos y 400 tareas tarda 0,07 ms en lugar de 1,72 ms. La ocupación de los dispositivos se calcula una vez por ronda, no en cada comparación.
- **El panel web** cambia solo lo que realmente cambió en cada actualización de 1,5 s. Las pestañas Tareas, Archivos y Dispositivos ya no se redibujan sin necesidad, así que los campos pulsados y los elementos desplegados no saltan.
- **Chat:** las respuestas largas se montan más rápido, sin ralentizarse con miles de tokens.
- **Herramientas de red:** ping comprueba cuatro puertos a la vez (como máximo 2 s en lugar de 8 s).
- **Cuentas y estado en la bandeja:** menos cálculos en cada actualización.

**Correcciones**
- La barra de estado del enjambre („Clúster en buen estado…”) podía tapar la barra de actualización. Ya no la tapa.
- Corregido un error de concurrencia en el código del chat.

**Para desarrolladores**
- Funciones largas del núcleo divididas en otras más pequeñas: elección de dispositivo, API de chat, ajustes del dispositivo, cuentas, ejecución de herramientas, búsqueda en internet.
- Nuevas pruebas: 3000 situaciones registradas del planificador comprueban que las decisiones del enjambre no cambiaron, además de una prueba de rendimiento.

## Antes (beta 47)
- El enjambre se centra en la IA. Se eliminaron los **servicios en contenedores** (Jellyfin, torrents, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, túnel de Cloudflare) junto con la instalación de Podman, Docker y cloudflared, y también los **recursos compartidos de archivos (NAS)**.
- Se mantienen: chat, modelos, clúster de modelos, memoria y ajuste fino, búsqueda en internet, API, herramientas de IA, archivos de resultados, sitio web desde GitHub, rutinas de IA y herramientas de red.
- Los contenedores iniciados por versiones anteriores siguen funcionando: deténlos con Podman o Docker.
- Panel traducido por completo al inglés, español, francés, ucraniano, chino e hindi.

## Descargas
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (la mayoría de teléfonos), `-armv7.apk` (antiguos de 32 bits), `-x86_64.apk` (Chromebooks, emuladores), `-universal.apk` (todo en uno)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32 bits) – descomprime y ejecuta `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Otro Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – descomprime y ejecuta `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – primer inicio: clic derecho → Abrir
- **Núcleos sueltos `swarm-<sistema>-<procesador>`** (avanzado): el programa del enjambre con su panel web, sin instalador y sin motor de modelos. El enjambre los usa para actualizaciones rápidas (unos 10 MB en lugar del paquete completo). También puedes ejecutarlos a mano en hardware poco habitual (FreeBSD, Raspberry Pi de 32 bits, RISC-V, servidor sin pantalla): `./swarm-linux-arm64`, panel en `http://127.0.0.1:7700`. Etiquetas: `amd64` – PC normal de 64 bits, `arm64` – teléfonos, Mac nuevos, Raspberry Pi 4/5, `arm` – Raspberry Pi de 32 bits, `386` – PC antiguo de 32 bits, `riscv64` – placas RISC-V, `darwin` – macOS.

**¿Ya tienes la aplicación?** Actualízala desde el panel del enjambre: *Dispositivos → Actualizaciones* (uno por uno, sin detener el enjambre).
Linux a mano: `sudo apt install ./iamtheswarm_*_amd64.deb` (sustituye la versión anterior).

Guía: README.es.md

</details>

<details>
<summary><b id="fr">🇫🇷 Français</b></summary>

⚠️ **Version bêta** – pour les tests. Après les tests : Actions → „Zatwierdź betę” (valider la bêta).

## Nouveautés de cette bêta

**Un essaim plus rapide (même comportement)**
- **Le planificateur** attribue les tâches environ 24 fois plus vite : une ronde pour 8 appareils et 400 tâches prend 0,07 ms au lieu de 1,72 ms. La charge des appareils est calculée une fois par ronde, et non à chaque comparaison.
- **Le panneau web** ne modifie, à chaque actualisation de 1,5 s, que ce qui a réellement changé. Les onglets Tâches, Fichiers et Appareils ne sont plus redessinés inutilement : les champs cliqués et les éléments dépliés ne sautent plus.
- **Chat :** les longues réponses sont assemblées plus vite, sans ralentissement à des milliers de tokens.
- **Outils réseau :** ping teste quatre ports à la fois (2 s au plus au lieu de 8 s).
- **Comptes et état dans la zone de notification :** moins de calculs à chaque actualisation.

**Corrections**
- La barre d'état de l'essaim („Cluster en bonne santé…”) pouvait masquer la barre de mise à jour. Ce n'est plus le cas.
- Correction d'un bogue de concurrence dans le code du chat.

**Pour les développeurs**
- Les longues fonctions du cœur sont découpées en fonctions plus petites : choix de l'appareil, API de chat, paramètres de l'appareil, comptes, lancement des outils, recherche sur internet.
- Nouveaux tests : 3000 situations enregistrées du planificateur vérifient que les décisions de l'essaim n'ont pas changé, plus un test de performance.

## Auparavant (bêta 47)
- L'essaim se concentre sur l'IA. Les **services en conteneurs** (Jellyfin, torrents, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, tunnel Cloudflare) ont été supprimés avec l'installation de Podman, Docker et cloudflared, ainsi que les **partages de fichiers (NAS)**.
- Restent : chat, modèles, cluster de modèles, mémoire et affinage, recherche sur internet, API, outils d'IA, fichiers de résultats, site web depuis GitHub, routines IA et outils réseau.
- Les conteneurs lancés par d'anciennes versions continuent de tourner – arrêtez-les avec Podman ou Docker.
- Panneau entièrement traduit en anglais, espagnol, français, ukrainien, chinois et hindi.

## Téléchargements
- **Android 10+ :** `IamTheSwarm-android-arm64.apk` (la plupart des téléphones), `-armv7.apk` (anciens 32 bits), `-x86_64.apk` (Chromebooks, émulateurs), `-universal.apk` (tout en un)
- **Windows 10/11 :** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32 bits) – décompressez et lancez `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS :** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE :** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Autre Linux :** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – décompressez et lancez `./install.sh`
- **macOS 11+ :** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – premier lancement : clic droit → Ouvrir
- **Cœurs seuls `swarm-<système>-<processeur>`** (utilisateurs avancés) : le programme de l'essaim avec son panneau web, sans installateur ni moteur de modèles. L'essaim les utilise pour des mises à jour rapides (environ 10 Mo au lieu du paquet complet). Vous pouvez aussi les lancer à la main sur du matériel inhabituel (FreeBSD, Raspberry Pi 32 bits, RISC-V, serveur sans écran) : `./swarm-linux-arm64`, panneau sur `http://127.0.0.1:7700`. Repères : `amd64` – PC 64 bits classique, `arm64` – téléphones, Mac récents, Raspberry Pi 4/5, `arm` – Raspberry Pi 32 bits, `386` – vieux PC 32 bits, `riscv64` – cartes RISC-V, `darwin` – macOS.

**Vous avez déjà l'application ?** Mettez-la à jour depuis le panneau de l'essaim : *Appareils → Mises à jour* (un par un, sans arrêter l'essaim).
Linux à la main : `sudo apt install ./iamtheswarm_*_amd64.deb` (remplace la version précédente).

Guide : README.fr.md

</details>

<details>
<summary><b id="uk">🇺🇦 Українська</b></summary>

⚠️ **Бета-версія** – для тестування. Після тестування: Actions → „Zatwierdź betę” (затвердити бету).

## Що нового в цій беті

**Швидший рій (поведінка та сама)**
- **Планувальник** розподіляє завдання приблизно в 24 рази швидше: один цикл для 8 пристроїв і 400 завдань триває 0,07 мс замість 1,72 мс. Зайнятість пристроїв рахується один раз на цикл, а не під час кожного порівняння.
- **Вебпанель** під час оновлення кожні 1,5 с змінює лише те, що справді змінилося. Вкладки Завдання, Файли та Пристрої більше не перемальовуються без потреби, тож натиснуті поля й розгорнуті елементи не стрибають.
- **Чат:** довгі відповіді складаються швидше, без уповільнення на тисячах токенів.
- **Мережеві інструменти:** ping перевіряє чотири порти одночасно (щонайбільше 2 с замість 8 с).
- **Облікові записи та стан у системному лотку:** менше обчислень під час кожного оновлення.

**Виправлення**
- Смуга стану рою („Кластер справний…”) могла закривати смугу з інформацією про оновлення. Тепер не закриває.
- Виправлено помилку одночасного доступу в коді чату.

**Для розробників**
- Довгі функції ядра розділено на менші: вибір пристрою, API чату, налаштування пристрою, облікові записи, запуск інструментів, пошук в інтернеті.
- Нові тести: 3000 записаних ситуацій планувальника перевіряють, що рішення рою не змінилися, а також тест продуктивності.

## Раніше (бета 47)
- Рій зосереджується на ШІ. Вилучено **служби в контейнерах** (Jellyfin, торенти, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, тунель Cloudflare) разом із встановленням Podman, Docker і cloudflared, а також **спільні теки (NAS)**.
- Залишилися: чат, моделі, кластер моделей, пам'ять і донавчання, пошук в інтернеті, API, інструменти ШІ, файли результатів, сайт із GitHub, рутини ШІ та мережеві інструменти.
- Контейнери, запущені старішими версіями, працюють далі – зупиніть їх через Podman або Docker.
- Панель повністю перекладено англійською, іспанською, французькою, українською, китайською та гінді.

## Завантаження
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (більшість телефонів), `-armv7.apk` (старіші 32-бітні), `-x86_64.apk` (Chromebook, емулятори), `-universal.apk` (усе в одному)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-біт) – розпакуйте й запустіть `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Інший Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – розпакуйте й запустіть `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – перший запуск: права кнопка → Відкрити
- **Окремі ядра `swarm-<система>-<процесор>`** (для досвідчених): програма рою з вебпанеллю, без інсталятора й без рушія моделей. Рій використовує їх для швидких оновлень (близько 10 МБ замість усього пакета). Їх також можна запустити вручну на нетиповому обладнанні (FreeBSD, 32-бітний Raspberry Pi, RISC-V, сервер без екрана): `./swarm-linux-arm64`, панель за адресою `http://127.0.0.1:7700`. Позначення: `amd64` – звичайний 64-бітний ПК, `arm64` – телефони, нові Mac, Raspberry Pi 4/5, `arm` – 32-бітний Raspberry Pi, `386` – старий 32-бітний ПК, `riscv64` – плати RISC-V, `darwin` – macOS.

**Уже маєте застосунок?** Оновіть його з панелі рою: *Пристрої → Оновлення* (по черзі, без зупинки рою).
Linux вручну: `sudo apt install ./iamtheswarm_*_amd64.deb` (замінює попередню версію).

Інструкція: README.uk.md

</details>

**Full Changelog**: `v0.7.1-beta.47...v0.7.1-beta.48`

---

## Wydanie v0.7.1-beta.47

- Tytuł: I am THE SWARM v0.7.1 beta 47
- Opublikowano: 2026-12-09T21:04:58Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.45 (ahead, liczba commitów: 6).

- i18n: uk/zh/hi segment 3
- i18n: es/fr/uk/zh/hi segment 4
- i18n: es/fr/uk/zh/hi segment 5
- Remove container services and file shares (NAS)
- i18n: complete es/fr/uk/zh/hi panel translations
- CI: unpack llama.cpp on Windows with 7-Zip when unzip is missing

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.45

- Tytuł: I am THE SWARM v0.7.1 beta 45
- Opublikowano: 2026-12-05T22:31:50Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

- Zgodnie z metadanymi wydań ten sam commit co v0.7.1-beta.44; brak nowych zmian w kodzie między nimi.

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.44

- Tytuł: I am THE SWARM v0.7.1 beta 44
- Opublikowano: 2026-12-05T02:04:53Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

- Porównanie z wcześniejszym beta.39 obejmuje odmienną linię historii, a nie wyłącznie zmiany tej wersji. Porównanie z v0.7.1-beta.38 zwraca również wcześniejsze commity; poniżej podano ostatnie, najbardziej związane z tym wydaniem wiadomości (według GitHub).
- WIP: slow model loading, model thinking, silent updates, i18n engine
- i18n: English catalogue completed, es/fr/uk/zh/hi part 1
- i18n: es/fr/uk/zh/hi part 2
- i18n: es/fr/uk/zh/hi part 3
- Complete RAG, LoRA, translations and internet search
- Merge commit '9c76233' into delivery-to-main
- Fix LoRA job repository checkout
- Fix Linux ARM64 and Windows LoRA builds
- Keep LoRA builds security-neutral and remove macOS 13
- Fix memory/learning panel, LoRA safety, keep-awake helper; drop LoRA CI jobs

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.5.1-beta.39

- Tytuł: I am THE SWARM v0.5.1 beta 39
- Opublikowano: 2026-12-05T01:08:29Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

- Porównanie z bezpośrednio wcześniejszym wydaniem było niedostępne. Opis commitu oznaczonego tagiem: Linux: after package installation, the running swarm immediately switches to the new version.

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.38

- Tytuł: I am THE SWARM v0.7.1 beta 38
- Opublikowano: 2026-12-04T22:05:40Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.37 (ahead, liczba commitów: 1).

- Panel: spis sekcji i zwijane karty, tryb pracy na Pulpicie, sortowanie i rozmiar modeli, zdarzenia

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.37

- Tytuł: I am THE SWARM v0.7.1 beta 37
- Opublikowano: 2026-12-04T21:07:15Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.35 (ahead, liczba commitów: 2).

- Silnik llama.cpp b12988 (obsługa gemma4), czytelny błąd nieznanej architektury, tryb pracy na wierzchu
- Android: odczyt celu rpc-server bez przerywania skryptu (pipefail przy brakującym pliku)

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.35

- Tytuł: I am THE SWARM v0.7.1 beta 35
- Opublikowano: 2026-12-04T17:06:19Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.34 (ahead, liczba commitów: 1).

- Aktualizacja przez koordynatora, wynik instalacji z Androida, pełny dziennik działań, przyciski trybu pracy

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.34

- Tytuł: I am THE SWARM v0.7.1 beta 34
- Opublikowano: 2026-12-04T16:47:43Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.32 (ahead, liczba commitów: 2).

- Poprawki: pamięć rozmowy i kompresja, większy kontekst, dzienniki, zakładki pod własnymi adresami, tryb Wymuś
- Tryb Wymuś z samoczynnym łagodzeniem, korzystanie ze swapu przy braku RAM

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.32

- Tytuł: I am THE SWARM v0.7.1 beta 32
- Opublikowano: 2026-12-04T15:33:06Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.31 (ahead, liczba commitów: 1).

- Foldery modeli, wyników i pobranych tworzone przy każdym starcie

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.31

- Tytuł: I am THE SWARM v0.7.1 beta 31
- Opublikowano: 2026-12-04T13:37:33Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.30 (ahead, liczba commitów: 1).

- Android: DNS po TCP z przejściem do kolejnego serwera, bez adresów lokalnych

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.30

- Tytuł: I am THE SWARM v0.7.1 beta 30
- Opublikowano: 2026-12-04T13:32:47Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.29 (ahead, liczba commitów: 1).

- Narzędzia: zadanie nie trafia na urządzenie bez programu

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.29

- Tytuł: I am THE SWARM v0.7.1 beta 29
- Opublikowano: 2026-12-04T13:27:43Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.28 (ahead, liczba commitów: 1).

- Gdzie są przechowywane modele – opcja przeniesiona z YuE2 Studio

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.28

- Tytuł: I am THE SWARM v0.7.1 beta 28
- Opublikowano: 2026-12-04T13:18:58Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.27 (ahead, liczba commitów: 1).

- Miejsce zapisu modeli: zmiana folderu z przeniesieniem pobranych modeli

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.27

- Tytuł: I am THE SWARM v0.7.1 beta 27
- Opublikowano: 2026-12-04T13:07:26Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.1-beta.25 (ahead, liczba commitów: 1).

- Panel na telefonie: nagłówek nie zasłania treści, zakładki w jednym przewijanym rzędzie, paski i formularze dopasowane do szerokości, tabele przewijane w kartach, pole czatu na całą szerokość; w aplikacji Android bez podwójnej nazwy; Android 15 bez wymuszonego edge-to-edge

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.25

- Tytuł: I am THE SWARM v0.7.1 beta 25
- Opublikowano: 2026-12-04T00:48:39Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

- Zgodnie z metadanymi wydań ten sam commit co v0.7.1-beta.26; brak nowych zmian w kodzie między nimi.

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.1-beta.26

- Tytuł: I am THE SWARM v0.7.1 beta 26
- Opublikowano: 2026-12-04T00:44:26Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.7.0-beta.24 (ahead, liczba commitów: 1).

- 0.7.1: modele producentów i aplikacji muzycznych, oznaczenie cenzury, pytanie o instalację aktualizacji, restart bez przerywania modeli i usług, DNS na Androidzie, poprawka załączników

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.7.0-beta.24

- Tytuł: I am THE SWARM v0.7.0 beta 24
- Opublikowano: 2026-12-04T00:17:01Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.6.1-beta.22 (ahead, liczba commitów: 2).

- 0.7.0: zakładka Narzędzia z instalatorem programów, opisy i samouczki usług, Pomoc/Samouczki/Informacje, kod QR pobierania, wszystkie systemy i architektury
- Porządki: usunięty przypadkowo dodany plik wykonywalny, .gitignore, README

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android 10+:** `IamTheSwarm-android-arm64.apk` (większość telefonów), `-armv7.apk` (starsze 32-bit), `-x86_64.apk` (Chromebooki, emulatory), `-universal.apk` (wszystkie naraz)
- **Windows 10/11:** `IamTheSwarm-windows-x64.zip`, `-arm64.zip` (Snapdragon), `-x86.zip` (32-bit) – rozpakuj i uruchom `IamTheSwarm.exe`
- **Debian/Ubuntu/Raspberry Pi OS:** `iamtheswarm_*_amd64.deb`, `_arm64.deb`, `_armhf.deb`, `_i386.deb`, `_riscv64.deb`
- **Fedora/openSUSE:** `iamtheswarm-*.x86_64.rpm`, `.aarch64.rpm`
- **Inny Linux:** `IamTheSwarm-linux-amd64.tar.gz` / `-arm64.tar.gz` – rozpakuj i uruchom `./install.sh`
- **macOS 11+:** `IamTheSwarm-macos-arm64.zip` (Apple Silicon), `-x64.zip` (Intel) – pierwsze uruchomienie: prawy przycisk → Otwórz
- Same rdzenie (dla zaawansowanych, także FreeBSD): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.6.1-beta.22

- Tytuł: I am THE SWARM v0.6.1 beta 22
- Opublikowano: 2026-12-03T23:01:14Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.6.1-beta.20 (ahead, liczba commitów: 1).

- CI: publikacja wydań zgodna z niezmiennymi wydaniami (szkic → pliki → publikacja); ręczne uruchomienie też wydaje betę; aktualizator pomija wydania bez plików

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.6.1-beta.20

- Tytuł: I am THE SWARM v0.6.1 beta 20
- Opublikowano: 2026-12-03T22:40:51Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.6.1-beta.19 (ahead, liczba commitów: 1).

- Create SECURITY.md for security policy and reporting

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.6.1-beta.19

- Tytuł: I am THE SWARM v0.6.1 beta 19
- Opublikowano: 2026-12-03T16:31:28Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.6.0-beta.18 (ahead, liczba commitów: 1).

- 0.6.1: opinie, pobrania i ocena zaufania modeli; kilka modeli w jednym zadaniu

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.6.0-beta.18

- Tytuł: I am THE SWARM v0.6.0 beta 18
- Opublikowano: 2026-12-03T16:24:02Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.5.2-beta.17 (ahead, liczba commitów: 1).

- 0.6.0: przeglądarka modeli Hugging Face, tryby czatu, usuwanie modeli, odłączanie od roju, ikony i powiadomienia

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.5.2-beta.17

- Tytuł: I am THE SWARM v0.5.2 beta 17
- Opublikowano: 2026-12-03T15:53:14Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.5.1-beta.15 (ahead, liczba commitów: 2).

- 0.5.2: wbudowany silnik na Linuksie, poprawki instalatora i katalogu modeli
- CI: wbudowany llama.cpp dla Linuksa – wybór pliku z listy wydania (.zip albo .tar.gz)

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.5.1-beta.15

- Tytuł: I am THE SWARM v0.5.1 beta 15
- Opublikowano: 2026-12-03T15:13:41Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.5.1-beta.13 (ahead, liczba commitów: 1).

- Add model download and chat attachment improvements

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.5.1-beta.13

- Tytuł: I am THE SWARM v0.5.1 beta 13
- Opublikowano: 2026-12-03T13:18:42Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.5.1-beta.12 (ahead, liczba commitów: 1).

- Linux: po instalacji paczki działający rój od razu przechodzi na nową wersję

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.5.1-beta.12

- Tytuł: I am THE SWARM v0.5.1 beta 12
- Opublikowano: 2026-12-03T13:12:06Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.5.0-beta.11 (ahead, liczba commitów: 1).

- 0.5.1: aktualizacje z panelu roju (po kolei, bez zatrzymywania roju)

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

**Masz już aplikację?** Zaktualizujesz ją z panelu roju: *Urządzenia → Aktualizacje* (po kolei, bez zatrzymywania roju).
Linux ręcznie: `sudo apt install ./iamtheswarm_*_amd64.deb` (zastępuje poprzednią wersję).

Instrukcja: README.md

---

## Wydanie v0.5.0-beta.11

- Tytuł: I am THE SWARM v0.5.0 beta 11
- Opublikowano: 2026-12-03T12:46:34Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.4.2-beta.10 (ahead, liczba commitów: 1).

- 0.5.0: konta użytkowników z hasłami i rolami, zdalne zarządzanie urządzeniami, szyfrowanie

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja: README.md

---

## Wydanie v0.4.2-beta.10

- Tytuł: I am THE SWARM v0.4.2 beta 10
- Opublikowano: 2026-12-03T12:33:04Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.4.1-beta.9 (ahead, liczba commitów: 1).

- 0.4.2: dołączanie do roju za zgodą (na urządzeniu albo u koordynatora)

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja: README.md

---

## Wydanie v0.4.1-beta.9

- Tytuł: I am THE SWARM v0.4.1 beta 9
- Opublikowano: 2026-12-03T11:57:09Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.4.0-beta.8 (ahead, liczba commitów: 1).

- 0.4.1: łączenie rojów po awarii sieci, sprzątanie plików, wznawianie po zaniku prądu, zmiana IP

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja: README.md

---

## Wydanie v0.4.0-beta.8

- Tytuł: I am THE SWARM v0.4.0 beta 8
- Opublikowano: 2026-12-03T11:14:25Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.3.0-beta.7 (ahead, liczba commitów: 1).

- 0.4.0: czekanie na mocniejsze urządzenia, potem mniejszy model; kopie i dociąganie modeli dowolnego rodzaju

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja: README.md

---

## Wydanie v0.3.0-beta.7

- Tytuł: I am THE SWARM v0.3.0 beta 7
- Opublikowano: 2026-12-03T10:53:23Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.3.0-beta.6 (ahead, liczba commitów: 1).

- Klaster modelu: najpierw najszybsze urządzenia, wolniejsze tylko gdy brakuje pamięci

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja: README.md

---

## Wydanie v0.3.0-beta.6

- Tytuł: I am THE SWARM v0.3.0 beta 6
- Opublikowano: 2026-12-03T05:07:03Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.3.0-beta.5 (ahead, liczba commitów: 1).

- Klaster modelu: jeden duży model na wielu urządzeniach (podział wg pamięci i szybkości), natywny skaner QR w aplikacji Android, cache rpc-server

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja: README.md

---

## Wydanie v0.3.0-beta.5

- Tytuł: I am THE SWARM v0.3.0 beta 5
- Opublikowano: 2026-12-03T00:55:19Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.3.0-beta.4 (ahead, liczba commitów: 1).

- CI: numer wersji paczek z kodu

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja: README.md

---

## Wydanie v0.3.0-beta.4

- Tytuł: I am THE SWARM v0.3.0 beta 4
- Opublikowano: 2026-12-03T00:51:59Z
- Kanał w chwili archiwizacji: beta

### Zmiany odnotowane w Git

Porównanie z v0.2.0 (ahead, liczba commitów: 1).

- 0.3.0: kody QR, automatyczna rola, pula mocy, API dla aplikacji AI (OpenAI/Ollama, obrazy, muzyka, wideo, mowa), usługi w stylu homedroid, wydania beta

### Pierwotny opis wydania

⚠️ **Wersja beta** – do testów. Po przetestowaniu: Actions → „Zatwierdź betę”.

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja: README.md

---

## Wydanie v0.2.0

- Tytuł: I am THE SWARM v0.2.0
- Opublikowano: 2026-12-03T00:14:09Z
- Kanał w chwili archiwizacji: stabilny

### Zmiany odnotowane w Git

- Pierwsze wydanie w rejestrze wydań: rdzeń, aplikacje Android/Windows/Linux oraz GitHub Actions (historyczny commit wydania).

### Pierwotny opis wydania

## Pliki do pobrania
- **Android (10+, arm64):** `IamTheSwarm-android-arm64.apk`
- **Windows 10/11 x64:** `IamTheSwarm-windows-x64.zip` – rozpakuj i uruchom `IamTheSwarm.exe`
- **Linux (Debian/Ubuntu):** `iamtheswarm_*_amd64.deb` / `iamtheswarm_*_arm64.deb`
- Same rdzenie (dla zaawansowanych): `swarm-*`

Instrukcja instalacji i pierwszego uruchomienia: README.md

---

