// I am THE SWARM – zakładki Pomoc, Samouczki i Informacje.
// Ładowane z rdzenia (/help.js); korzysta z funkcji panelu (esc, store, goTab, S…).
"use strict";

const HELP_OS = { windows: "🖥️ Windows", linux: "🐧 Linux", android: "📱 Android", darwin: "🍎 macOS" };
const PROJECT_HOME = "https://github.com/repositories/1481436638";
// Use the canonical project URL learned from the repository ID, with a neutral fallback.
function projectLink(suffix = "") {
  const update = (S && S.state && S.state.update) || {};
  for (const release of [update.beta, update.stable]) {
    const base = (release && release.projectURL) || "";
    if (/^https:\/\/github\.com\/[A-Za-z0-9-]+\/[A-Za-z0-9_.-]+$/.test(base) && !base.endsWith("/.") && !base.endsWith("/..")) return base + suffix;
  }
  return PROJECT_HOME;
}

function helpOS() {
  const own = S && S.state && S.state.nodes[S.self] ? S.state.nodes[S.self].platform : "linux";
  return store.get("helpOS", own || "linux");
}
function goHelp(id) { goTab("pomoc", "h-" + id); }

// ---- małe klocki treści ----
const hb = (label, js) => `<button class="b2" style="margin:2px 4px 2px 0" onclick="${js}">${label}</button>`;
const hgo = (tab, label, anchor) => hb("→ " + (label || tab), `goTab('${tab}'${anchor ? `,'${anchor}'` : ""})`);
const hos = (which, html) => which.split(",").includes(helpOS()) ? html : "";
const hk = t => `<code>${t}</code>`;
const hsteps = arr => `<ol style="padding-left:20px;margin:6px 0">${arr.map(x => `<li style="margin:4px 0">${x}</li>`).join("")}</ol>`;
const hul = arr => `<ul style="padding-left:20px;margin:6px 0">${arr.map(x => `<li style="margin:3px 0">${x}</li>`).join("")}</ul>`;
const htip = t => `<div class="small" style="border-left:3px solid var(--acc);padding:4px 10px;margin:8px 0;background:rgba(179,77,255,.06)">💡 ${t}</div>`;

// =====================================================================
// POMOC – działy opisujące każdy element aplikacji
// =====================================================================
const HELP = [
  { id: "start", t: "🚀 Pierwsze kroki", b: () => `
    <p>I am THE SWARM łączy Twoje urządzenia (komputery, telefony) w jeden <b>rój</b>, który razem liczy zadania AI: rozmowy, obrazy, mowę i muzykę. Każde urządzenie może być <b>koordynatorem</b> (rozdziela pracę) albo <b>elementem</b> (liczy). Rolę rój wybiera sam – i przekazuje ją dalej, gdy koordynator zniknie.</p>
    <h4>Instalacja na tym systemie (${HELP_OS[helpOS()]})</h4>
    ${hos("windows", hsteps([
      `Pobierz instalator <b>IamTheSwarm-windows-x64-setup.exe</b> (komputery z procesorem ARM: <b>-arm64-setup.exe</b>, stare 32-bitowe: <b>-x86-setup.exe</b>) z ${hb("strony wydań", `window.open('${projectLink('/releases')}')`)}`,
      "Uruchom instalator – nie potrzebuje uprawnień administratora. Doda aplikację do menu Start i (do wyboru) do autostartu; odinstalujesz ją w Ustawieniach → Aplikacje.",
      "Panel roju otwiera się w przeglądarce. Aplikacja działa w tle jako ikona w zasobniku obok zegara – stamtąd otworzysz panel ponownie.",
      "Wersja przenośna bez instalacji: <b>IamTheSwarm-windows-x64.zip</b> – rozpakuj do stałego folderu i uruchom <b>IamTheSwarm.exe</b>.",
      "Przy pierwszym uruchomieniu Windows SmartScreen może ostrzec o nieznanym wydawcy: <i>Więcej informacji → Uruchom mimo to</i>.",
      "Zapora Windows zapyta o dostęp do sieci – zezwól dla <b>sieci prywatnych</b>.",
      "Przejdź kreator: utworzy nowy rój albo dołączy do istniejącego w sieci."]))}
    ${hos("linux", hsteps([
      `Debian/Ubuntu/Mint: pobierz paczkę <b>.deb</b> dla swojej architektury (amd64 – zwykły PC, arm64 – Raspberry Pi 4/5 64-bit, armhf – Raspberry Pi 32-bit, i386, riscv64) i zainstaluj: ${hk("sudo apt install ./iamtheswarm_*_amd64.deb")}`,
      `Fedora/openSUSE: paczka <b>.rpm</b>: ${hk("sudo dnf install ./iamtheswarm-*.x86_64.rpm")}`,
      `Inne dystrybucje (Arch, Alpine…): archiwum <b>IamTheSwarm-linux-&lt;arch&gt;.tar.gz</b> – rozpakuj i uruchom ${hk("./install.sh")} (instalacja w katalogu domowym, bez sudo).`,
      "Uruchom „I am THE SWARM” z menu programów. Aplikacja działa jako usługa użytkownika (systemd) i startuje po zalogowaniu; ikona pojawia się w zasobniku.",
      "Przejdź kreator w otwartej przeglądarce."]))}
    ${hos("android", hsteps([
      `Pobierz APK: większość telefonów – <b>IamTheSwarm-android-arm64.apk</b>; starsze 32-bitowe – <b>-armv7.apk</b>; Chromebooki i emulatory – <b>-x86_64.apk</b>; nie wiesz – <b>-universal.apk</b> (większy, działa wszędzie).`,
      "Otwórz plik i zezwól przeglądarce/menedżerowi plików na instalację z nieznanych źródeł.",
      "Play Protect może ostrzec, że aplikacja jest nieznana: <i>Więcej szczegółów → Zainstaluj mimo to</i>. Aplikacja nie pochodzi ze Sklepu Play, dlatego ostrzeżenie jest normalne.",
      "Uruchom aplikację, zezwól na powiadomienia i pracę w tle (bez optymalizacji baterii).",
      "W kreatorze naciśnij <b>Skanuj kod QR</b> i zeskanuj kod z panelu innego urządzenia – albo utwórz nowy rój."]))}
    ${hos("darwin", hsteps([
      "Pobierz <b>IamTheSwarm-macos-arm64.zip</b> (Apple Silicon: M1–M4) albo <b>-x64.zip</b> (Intel).",
      "Rozpakuj i przeciągnij <b>I am THE SWARM.app</b> do folderu Programy.",
      "Aplikacja nie jest podpisana przez Apple: przy pierwszym uruchomieniu kliknij ją prawym przyciskiem → <i>Otwórz</i> → <i>Otwórz</i>. Gdy macOS nadal blokuje: Ustawienia systemowe → Prywatność i ochrona → <i>Otwórz mimo to</i>.",
      "Panel otworzy się w przeglądarce. Autostart: aplikacja dodaje się do rzeczy otwieranych po zalogowaniu."]))}
    <h4>Kolejne urządzenia</h4>
    <p>W panelu wybierz ${hgo("urzadzenia", "Urządzenia")} → <b>+ Dodaj urządzenie</b>. Okno pokazuje <b>kod QR roju</b> (telefon skanuje go aparatem) i <b>kod QR do pobrania aplikacji</b> dla wybranego systemu. ${hb("Pokaż teraz", "addDevice()")}</p>
    ${htip("Wszystkie urządzenia muszą być w tej samej sieci Wi‑Fi/LAN. Rój znajduje się sam (rozgłoszenia UDP na porcie 7701).")}` },

  { id: "pulpit", t: "🏠 Pulpit", b: () => `
    <p>Podsumowanie roju: pasek stanu (zielony – wszystko działa, żółty – czegoś brakuje, czerwony – brak koordynatora), karty urządzeń z obciążeniem procesora, RAM, temperaturą i baterią oraz ostatnie zdarzenia.</p>
    ${hul([
      "<b>👑 koordynator</b> – urządzenie, które rozdziela zadania; <b>rada</b> – urządzenia, które głosują przy wyborze nowego koordynatora.",
      "<b>pauza: …</b> – urządzenie chwilowo nie przyjmuje pracy (bateria, temperatura, wstrzymanie ręczne).",
      "<b>użycza RAM</b> – urządzenie udostępnia pamięć do dzielenia dużego modelu.",
      "<b>Model</b> – wczytany model i jaki procent modelu trzyma urządzenie: 100% – cały model tutaj; przy modelu podzielonym między urządzenia – udział każdego z nich i urządzenie, które go prowadzi.",
      "<b>RAM dla klastra</b> i <b>wątki dla klastra</b> – ile rój naprawdę dostaje. Gdy jest mniej, niż ustawiono, w nawiasie widać powód: w trybie automatycznym rój bierze tylko pamięć, której nie używają inne programy, a wątki zmniejsza przy oszczędzaniu baterii, chłodzeniu albo obciążeniu przez inne programy; liczba wątków nie przekroczy liczby rdzeni (wyjątek: tryb ⚠ Wymuś, oznaczony na karcie plakietką „wymuszone limity”).",
      "Kliknięcie karty urządzenia przenosi do jego ustawień."])}
    <p class="small">Każda zakładka ma własny adres (np. <code>/czat</code>, <code>/modele</code>) – otworzysz ją w osobnej karcie albo oknie przeglądarki kliknięciem z Ctrl, środkowym przyciskiem myszy albo z menu „Otwórz w nowej karcie”.</p>
    ${hgo("pulpit", "Pulpit")}` },

  { id: "czat", t: "💬 Czat", b: () => `
    <p>Rozmowa z modelami AI roju. Koordynator wybiera urządzenie, które najlepiej da radę; jeśli zniknie w trakcie, odpowiedź zostanie dokończona na innym.</p>
    <h4>Tryby (przyciski nad polem wpisywania)</h4>
    ${hul([
      "<b>💬 Czat</b> – rozmowa i analiza (model językowy).",
      "<b>✍️ Teksty</b> – pisanie, poprawianie, tłumaczenie i streszczanie tekstów.",
      "<b>🧩 Multimodalny</b> – pytania o obrazy, zrzuty ekranu i dokumenty (model z plikiem <i>mmproj</i>).",
      "<b>🖼 Obraz</b>, <b>🎬 Wideo</b>, <b>🎵 Muzyka</b> – zadanie dla narzędzia roju o tym przeznaczeniu. ⚠ przy trybie oznacza, że żadne urządzenie nie ma takiego narzędzia – dodasz je w zakładce " + hgo("narzedzia", "Narzędzia") + "."])}
    <h4>Pamięć rozmowy i kompresja</h4>
    ${hul([
      "Model dostaje przy każdym pytaniu całą rozmowę – także błędy działania modelu i wyniki zadań narzędzi. Cała rozmowa zapisuje się w przeglądarce (bez limitu wiadomości); „Wyczyść” zaczyna od nowa.",
      "Gdy rozmowa zajmuje ok. 70% kontekstu modelu (widać to pod odpowiedzią: „kontekst X% z N”) albo przestaje się mieścić, panel <b>kompresuje</b> starszą część: model pisze jej streszczenie, a cztery ostatnie wiadomości zostają w całości. Przycisk <b>🗜 Kompresuj</b> robi to na żądanie.",
      "Skompresowane wiadomości nie znikają – są pod „🗜 Skompresowane wiadomości” do przeczytania, razem z wcześniejszymi streszczeniami.",
      "Kontekst ustawiasz w ustawieniach urządzenia („Kontekst (tokeny)”, domyślnie 16 384, na telefonie 8 192). Rdzeń sam go zmniejsza, gdy model był uczony na krótszym albo gdy pamięć podręczna kontekstu nie zmieści się w RAM obok modelu."])}
    <h4>Szybkość odpowiedzi</h4>
    ${hul([
      "Pod odpowiedzią widać <b>tok/s</b> – ile tokenów (kawałków słów) na sekundę wygenerował model; „~” oznacza wartość szacowaną (zewnętrzny serwer nie podał dokładnej). Ta sama liczba jest w szczegółach zadania.",
      "Wbudowany silnik sam przyspiesza pracę: trzyma pamięć kontekstu w 8 bitach (o połowę mniej RAM i szybsze długie rozmowy) i nie czyta od nowa całej rozmowy przy kolejnym pytaniu.",
      "<b>Model pomocniczy</b> – gdy na urządzeniu jest mały model z tej samej rodziny (np. Qwen2.5 0.5B dla Qwen2.5 7B), podpowiada on kilka słów naprzód, a duży sprawdza je za jednym razem. Pod odpowiedzią widać, jaka część podpowiedzi trafiła. Rój dobiera go sam, gdy starczy pamięci.",
      "Gdy silnik nie przyjmie któregoś przyspieszenia (nietypowy model albo urządzenie), rój uruchamia model jeszcze raz bez niego – odpowiedź przyjdzie, tylko wolniej."])}
    <h4>Załączniki</h4>
    ${hul([
      "📎 dołącza pliki; możesz też <b>wkleić</b> (Ctrl+V) obraz lub plik ze schowka albo przeciągnąć go na okno.",
      "Obrazy trafiają do modelu multimodalnego; pliki tekstowe są wklejane do rozmowy; audio i wideo – do narzędzi.",
      "Do <b>przerobienia obrazu</b> wybierz tryb 🖼 Obraz – model językowy opisze obraz, ale go nie zmieni.",
      "„Załącznik jest już niedostępny” – plik usunięto z roju (zakładka Pliki) albo rozmowa pochodzi z innego roju. Wyczyść rozmowę (przycisk „Wyczyść”)."])}
    <h4>Wybór modelu</h4>
    ${hul([
      "<b>auto</b> – najlepszy dostępny model do rozmowy.",
      "<b>🧠 rój dobiera model(e)</b> – rój sam wybiera model do zadania (kod, obrazy, rozmowa); gdy w wiadomości są obrazy, model multimodalny najpierw je opisuje, a odpowiada mocniejszy model tekstowy.",
      "<b>Zapytaj kilka modeli naraz</b> – to samo pytanie trafia równolegle do kilku modeli (także na różnych urządzeniach), a jeden z nich łączy odpowiedzi. Szczegóły każdej odpowiedzi rozwiniesz pod wiadomością.",
      "<b>Tylko ten model</b> (tryb ścisły) – nie przechodź na mniejszy model, gdy mocniejsze urządzenia są zajęte; zamiast tego czekaj."])}
    ${htip("Błąd „ten model nie rozumie obrazów” oznacza model bez pliku mmproj. Pobierz model z kategorii Modele → Modele multimodalne.")}
    ${hgo("czat", "Czat")}` },

  { id: "zadania", t: "📋 Zadania", b: () => `
    <p>Lista wszystkich zadań: rozmowy, narzędzia, rutyny. Stany: <b>w kolejce</b>, <b>liczy</b>, <b>czeka</b> (brak urządzenia – rój poczeka i spróbuje ponownie), <b>gotowe</b>, <b>błąd</b>, <b>anulowane</b>.</p>
    ${hul(["Kliknij zadanie, aby zobaczyć wynik, pliki, parametry i dziennik programu.", "Zadanie przerwane przez zniknięcie urządzenia jest automatycznie przenoszone na inne (narzędzia z obsługą wznawiania kontynuują od miejsca przerwania).", "<b>+ Nowe zadanie narzędzia</b> – uruchamia dowolne narzędzie z formularzem parametrów."])}
    ${hgo("zadania", "Zadania")}` },

  { id: "pliki", t: "📁 Pliki", b: () => `
    <p>Wyniki narzędzi i pliki wgrane z przeglądarki. Plik może mieć kopie na kilku urządzeniach – pobierzesz go, dopóki któraś kopia jest dostępna.</p>
    ${hul(["<b>⬆ Wgraj plik</b> – plik trafia na to urządzenie i jest widoczny w całym roju.", "<b>💾 Zapisz na urządzeniu…</b> – kopiuje plik przez Wi‑Fi na wybrane urządzenie.", "Usunięcie pliku kasuje go z dysków wszystkich urządzeń – także tych, które wrócą do sieci później."])}
    ${hgo("pliki", "Pliki")}` },

  { id: "modele", t: "🧠 Modele", b: () => `
    <p>Wszystkie modele widoczne w roju i źródła nowych.</p>
    <h4>Kategorie i Hugging Face</h4>
    ${hul([
      "<b>Kategorie modeli</b> – modele zgrupowane według zastosowania (czat, kod, obrazy, mowa, muzyka, wideo, <b>Modele multimodalne</b> z podziałem na rodzaje).",
      "<b>Hugging Face – wszystkie modele</b> – wyszukiwarka ze wszystkimi kategoriami Hugging Face (po polsku), filtrami (sortowanie, biblioteka/format, język, licencja, autor) i opcją <b>tylko nieocenzurowane</b>.",
      "Przy każdym modelu: liczba pobrań, polubienia, dyskusje użytkowników (opinie) i <b>ocena zaufania</b>: Zaufany / Raczej zaufany / Ostrożnie / Niezaufany – z uzasadnieniem (autor, popularność, wiek, bezpieczny format plików, licencja, skan Hugging Face).",
      "Pobieranie: wybierz pliki albo całe repozytorium i urządzenie docelowe. Do modeli GGUF wybierz jedną kwantyzację – <b>Q4_K_M</b> to dobry kompromis; model powinien zająć najwyżej ~70% wolnego RAM urządzenia.",
      "Niektóre modele wymagają akceptacji licencji – wtedy dodaj <b>Token Hugging Face</b> (przycisk w wyszukiwarce).",
      "<b>MoE</b> (mixture of experts, np. Qwen3 30B A3B, gpt-oss 20B) – duży plik, ale na każde słowo model czyta tylko część (np. 3 z 30 mld parametrów), więc odpowiada tak szybko jak model kilka razy mniejszy. Potrzebuje tyle RAM, ile waży plik. Przy modelu „auto” rój pomija modele, które na danym urządzeniu dawałyby mniej niż 2 tok/s, jeśli jest szybszy wybór.",
      "<b>pomocniczy</b> – mały model, który przyspiesza większy z tej samej rodziny (dekodowanie spekulatywne); wystarczy pobrać go na to samo urządzenie."])}
    <h4>Modele producentów i aplikacji</h4>
    ${hul([
      "<b>Producenci</b>: Google (Gemma), OpenAI (gpt-oss, Whisper), Meta (Llama), Mistral AI, Cohere (Command, Aya), DeepSeek – oficjalne modele z Hugging Face; przycisk <b>GGUF…</b> szuka wersji, które działają w roju.",
      "<b>Anthropic</b> i <b>Skild AI</b> nie udostępniają wag swoich modeli – nie ma czego pobrać. Możesz obejrzeć repozytoria innych autorów z ich nazwą (oznaczone ⚠ NIEOFICJALNE).",
      "<b>Safe Superintelligence ⚠</b> nie opublikowała żadnego modelu. Opcja eksperymentalna pokazuje repozytoria podające się za SSI – nie pochodzą od SSI, mogą być fałszywe lub szkodliwe; na własną odpowiedzialność.",
      "<b>Aplikacje muzyczne</b>: modele dla ACE-Step, acestep.cpp, audio.cpp, HOT-Step, MiniMax Music 3, YuE (YuE2 Studio) i HeartMuLa. Pobrane repozytorium trafia do Modele/&lt;autor&gt;__&lt;nazwa&gt; – wskaż ten folder w aplikacji."])}
    <h4>Cenzura modeli</h4>
    ${hul([
      "Przy każdym modelu do pobrania jest znaczek: <b>🔓 nieocenzurowany</b> (usunięty filtr odmów – abliterated/uncensored), <b>🔒 z filtrem bezpieczeństwa</b> (oficjalny model czatu, odmawia części próśb; modele z Chin dodatkowo omijają tematy polityczne), <b>◐ bazowy</b> (bez dostrajania do rozmowy), <b>❔ nieznane</b>, <b>– nie dotyczy</b> (np. rozpoznawanie mowy).",
      "To ocena automatyczna po nazwie i tagach – najedź na znaczek, żeby zobaczyć uzasadnienie. W wyszukiwarce filtr <b>Cenzura</b> pokaże tylko wybrany rodzaj.",
      "Modele nieocenzurowane odpowiadają także na prośby o treści szkodliwe – używasz ich na własną odpowiedzialność."])}
    <h4>Zarządzanie</h4>
    ${hul([
      "<b>Wszystkie modele w roju</b> – tabela: który model jest na którym urządzeniu; ustawisz liczbę kopii (rój sam dociągnie model na kolejne urządzenia) i usuniesz model (🗑) z jednego urządzenia albo z całego roju.",
      "<b>🐝 Klaster modelu</b> – jeden duży model liczony na wielu urządzeniach naraz (urządzenie główne + pomocnicy udostępniający RAM).",
      "<b>Modele zapasowe</b> – co zrobić, gdy brakuje mocnego urządzenia: rój czeka określoną liczbę sekund (Ustawienia → Ciągłość pracy), potem używa mniejszego modelu.",
      "<b>Przeznaczenie modeli</b> (zakładka API) – ręczne oznaczenie, do czego służy model, gdy rój źle rozpoznał to po nazwie."])}
    ${hgo("modele", "Modele")}` },

  { id: "narzedzia", t: "🛠 Narzędzia", b: () => `
    <p>Narzędzia to programy uruchamiane przez rój: tworzenie obrazów, transkrypcja, czytanie tekstu, muzyka, wideo, konwersje. Każde urządzenie ma własną listę – zadanie trafia do urządzenia, które ma narzędzie o potrzebnym przeznaczeniu i dość pamięci.</p>
    <h4>Dodawanie</h4>
    ${hsteps([
      "W sekcji <b>Programy dla narzędzi i usług</b> wybierz urządzenie i zainstaluj potrzebny program (np. stable-diffusion.cpp) – rój pobierze go sam.",
      "W <b>Dodaj narzędzie</b> wybierz urządzenie i szablon, kliknij <b>+ Dodaj i dostosuj</b>.",
      "W formularzu sprawdź program i parametry, zapisz. Tabela pokaże ✓, gdy program jest dostępny.",
      "Narzędzie od razu działa w czacie (tryby 🖼 🎬 🎵) i w API."])}
    <h4>Formularz narzędzia</h4>
    ${hul([
      "<b>Program</b> – polecenie (np. sd-cli) albo pełna ścieżka.",
      `<b>Argumenty</b> – po jednym w linii. Zmienne: ${hk("{nazwa_parametru}")}, ${hk("{out}")} – folder wyników, ${hk("{threads}")} – przydzielone wątki, ${hk("{models}")} – folder modeli, ${hk("{tools}")} – folder programów, ${hk("{job}")}, ${hk("{rpc}")} – urządzenia z puli mocy.`,
      `Linia w nawiasach kwadratowych jest <b>opcjonalna</b> – np. ${hk("[-i {image}]")} trafi do polecenia tylko, gdy użytkownik dołączy obraz.`,
      "<b>Tekst na wejście</b> – treść podawana programowi na standardowe wejście (np. tekst dla Piper).",
      "<b>Parametry</b> – pola okna uruchamiania: tekst, długi tekst, liczba, lista wyboru (opcje rozdzielone |), plik (wgrywany i przesyłany na urządzenie), model z roju (dociągany, jeśli urządzenie go nie ma).",
      "Program dostaje też zmienne środowiskowe SWARM_OUT, SWARM_THREADS, SWARM_RAM_MB i SWARM_RESUME; postęp pokazuj wypisując „NN%”."])}
    <h4>Programy (instalator)</h4>
    ${hul([
      "<b>pobierz z GitHuba</b> – gotowe pliki z oficjalnych wydań, bez uprawnień administratora (folder Narzedzia obok danych roju), sprawdzane sumą SHA-256.",
      "<b>menedżer pakietów systemu</b> (Linux z paczki .deb/.rpm) – apt/dnf/zypper/pacman przez usługę systemową aplikacji; tylko programy z listy.",
      "<b>winget</b> (Windows) i <b>Homebrew</b> (macOS) – Windows może zapytać o zgodę administratora.",
      "Android nie pozwala uruchamiać pobranych programów – narzędzia działają na komputerach roju, a telefon może je zlecać."])}
    ${hgo("narzedzia", "Narzędzia")}` },

  { id: "uslugi", t: "🧩 Usługi", b: () => `
    <p>Strona WWW i rutyny AI działające w roju.</p>
    ${hul([
      "<b>Strona WWW</b> – prosty serwer stron z automatycznym wdrażaniem z repozytorium GitHub.",
      "<b>Rutyny AI</b> – zaplanowane zapytania (np. poranne podsumowanie) zapisywane jako pliki."])}
    ${hgo("uslugi", "Usługi")}` },

  { id: "urzadzenia", t: "📱 Urządzenia", b: () => `
    <p>Lista urządzeń roju z wersją aplikacji, stanem i zarządzaniem.</p>
    <h4>Dodawanie</h4>
    ${hul([
      "<b>+ Dodaj urządzenie</b> – kod QR roju (telefon skanuje go aparatem albo przyciskiem w kreatorze), kod dołączenia do wklejenia na komputerze oraz <b>kod QR do pobrania aplikacji</b> dla wybranego systemu i architektury. " + hb("Otwórz", "addDevice()"),
      "Kod zawiera klucz roju – nie pokazuj go obcym."])}
    <h4>Zarządzanie urządzeniem</h4>
    ${hul([
      "<b>↻ Uruchom ponownie</b>, <b>⏸ Wstrzymaj pracę</b>, <b>⏹ Zamknij aplikację</b>, <b>📜 Dziennik</b> (aplikacja, silnik modeli i rpc-server; szukanie, kolorowanie błędów, pobranie całości – pliki w folderze danych aplikacji, podfolder <code>logi</code>, z datą przy każdym wierszu, 5 plików po 5 MB; poziom szczegółowości ustawiasz w ustawieniach urządzenia – „wszystko” zapisuje każde żądanie, przydatne do zgłaszania błędów, sekrety są maskowane), <b>👑 Uczyń koordynatorem</b>, <b>⛓ Odłącz od roju</b> (z pytaniem: działaj dalej jako osobny rój albo zakończ).",
      "<b>Ogólne i foldery</b> – nazwa, foldery wyników, pobranych plików i pamięci podręcznej. Folder modeli zmienisz w " + hgo("ustawienia", "Ustawienia → Gdzie są przechowywane modele", "mdirBox") + " (przycisk <b>Przenieś…</b> prowadzi tam) – pobrane modele przenoszą się razem z nim, np. na większy dysk albo kartę pamięci.",
      "<b>Zasoby i zachowanie</b> – tryb automatyczny (aplikacja sama dopasowuje się do baterii i temperatury) albo ręczne limity; ustawiona liczba wątków obowiązuje w obu trybach (w automatycznym rój zmniejsza ją przy baterii, temperaturze i obciążeniu), limit RAM w trybie automatycznym obejmuje tylko wolną pamięć. Tryb zmienisz też przyciskami w " + hgo("ustawienia", "Ustawienia → Tryb pracy urządzeń", "modeBox") + " (każde urządzenie albo wszystkie naraz). Tryb <b>⚠ Wymuś</b> bierze dokładnie ustawione wartości – wątki także ponad liczbę rdzeni, pełny limit RAM nawet kosztem innych programów, bez zmniejszania przy obciążeniu; urządzenie może wtedy zwalniać, a w skrajnych przypadkach system może siłowo zamknąć procesy – wtedy urządzenie samo przechodzi na lżejsze ustawienia (wątki −1, RAM −1 GB na krok, aż do wartości trybu automatycznego; zmiana ustawień zaczyna od nowa; progi baterii i temperatury działają dalej). <b>Swap</b>: gdy model albo narzędzie nie zmieści się w RAM żadnego urządzenia, nawet po podzieleniu, rój uruchomi je na urządzeniu, na którym zmieści się razem ze swapem (wolniej; można wyłączyć w ustawieniach urządzenia); zadania naraz; rola w roju; co robić po połączeniu z Wi‑Fi (zapytaj o zgodę / dołącz sam / nie uruchamiaj).",
      "<b>Silnik LLM</b> – ścieżka llama-server (puste = wbudowany), kontekst, dodatkowe argumenty, trzymanie modelu w pamięci, pamięć kontekstu (8 bitów domyślnie, 16 bitów albo 4 bity) i przyspieszanie modelem pomocniczym. Zmiany działają od następnego pytania. Na telefonach i procesorach z rdzeniami szybkimi i oszczędnymi rój liczy domyślnie tylko na szybkich.",
      "<b>Dzielenie dużych modeli</b> – udostępnianie RAM innym (rpc-server).",
      "<b>Zewnętrzne serwery</b> – Ollama, LM Studio i inne serwery zgodne z OpenAI jako dodatkowe źródła modeli.",
      "<b>Test wydajności</b> – mierzy moc obliczeniową i pamięć; wynik pomaga rojowi dobierać zadania."])}
    <h4>Aktualizacje (per urządzenie)</h4>
    ${hul(["Przy każdym urządzeniu widać jego <b>wersję</b>, a gdy jest nowe wydanie – przycisk <b>Aktualizuj</b> (obok <b>↻ Uruchom ponownie aplikację</b>, model zostaje w pamięci).", "Pełny przegląd i ustawienia aktualizacji (kanał beta/stabilny, tryb instalacji, aktualizacja całego roju po kolei, podpis wydań) są w " + hgo("ustawienia", "Ustawienia → Aktualizacje") + ". Gdy jest nowa wersja, przy zakładce <b>Ustawienia</b> świeci zielona kropka, a na <b>Pulpicie</b> widać informację o dostępnym wydaniu.", "Aktualizację tego urządzenia albo całego roju uruchomisz też z menu aplikacji (Android), ikony w zasobniku (Windows, Linux) i skrótu w menu programów (Linux)."])}
    ${hgo("urzadzenia", "Urządzenia")}` },

  { id: "siec", t: "📶 Sieć", b: () => `
    <p>Opóźnienia między urządzeniami, siła sygnału Wi‑Fi oraz narzędzia sieciowe: <b>Wake on LAN</b> (budzenie komputerów), ping, DNS, trasa, skan portów i test prędkości między urządzeniami.</p>
    ${htip("Wysokie opóźnienia telefonów zwykle oznaczają oszczędzanie energii Wi‑Fi – aplikacja włącza tryb niskich opóźnień, gdy pracuje.")}
    <h4>Porty używane przez rój</h4>
    ${hul([hk("7700/tcp") + " – panel i API", hk("7701/udp") + " – wykrywanie urządzeń w sieci", hk("7703/tcp") + " – szyfrowana komunikacja między urządzeniami (TLS)", hk("50052/tcp") + " – dzielenie modelu (rpc-server), " + hk("50053") + " – jego szyfrowany tunel"])}
    ${hos("linux", htip("Z zaporą ufw: <code>sudo ufw allow from 192.168.0.0/16 to any port 7700:7703 proto tcp</code> i <code>sudo ufw allow 7701/udp</code>."))}
    ${hgo("siec", "Sieć")}` },

  { id: "api", t: "🔌 API dla innych aplikacji", b: () => `
    <p>Rój udostępnia API zgodne z <b>OpenAI</b> i <b>Ollamą</b> – możesz podłączyć Open WebUI, Continue, SillyTavern, własne skrypty itd. Zapytanie wysyłasz do dowolnego urządzenia, a rój sam dobiera model i urządzenie.</p>
    ${hul([
      `Adres: ${hk("http://ADRES-URZĄDZENIA:7700/v1")}, klucz API: klucz aplikacji z zakładki API (albo klucz roju).`,
      `Wirtualne modele: ${hk("auto")}, ${hk("swarm-auto")} (rój dobiera model/łańcuch modeli), ${hk("swarm-chat")}, ${hk("swarm-code")}, ${hk("swarm-vision")}, ${hk("swarm-embedding")}.`,
      `Kilka modeli naraz: ${hk("POST /v1/swarm/multi")} z polami models, messages, combine.`,
      `Obrazy, mowa, transkrypcja, muzyka, wideo: ${hk("/v1/images/generations")}, ${hk("/v1/audio/speech")}, ${hk("/v1/audio/transcriptions")}, ${hk("/v1/music/generations")}, ${hk("/v1/videos")} – korzystają z narzędzi roju.`,
      "Każda aplikacja może mieć własny klucz z ustawieniem: tylko wskazany model (ścisły) albo czekanie na mocniejsze urządzenie."])}
    ${hgo("api", "API")}` },

  { id: "zdarzenia", t: "🕒 Zdarzenia", b: () => `<p>Oś czasu roju: zmiany koordynatora, dołączanie i znikanie urządzeń, zadania, pobrania, instalacje programów, aktualizacje i błędy. Najważniejsze zdarzenia pojawiają się też jako powiadomienia (telefon) i dymki przy ikonie w zasobniku (komputer).</p>${hgo("zdarzenia", "Zdarzenia")}` },

  { id: "ustawienia", t: "⚙️ Ustawienia", b: () => `
    ${hul([
      "<b>Rój</b> – nazwa roju, domyślny model, kanał aktualizacji (beta/stabilny) i tryb aktualizacji (tylko powiadamiaj / instaluj sam).",
      "<b>Aktualizacje</b> – przegląd wersji urządzeń i dostępnego wydania, <b>Aktualizuj wszystkie</b> (po kolei, bez zatrzymywania roju), kanał i tryb instalacji oraz czas na dokończenie zadań. <b>Podpis aktualizacji</b>: możesz ustawić własny klucz publiczny – wtedy urządzenia instalują tylko wydania podpisane Twoim kluczem offline (nawet przejęty GitHub nie podstawi kodu). Szczegóły: docs/PODPISYWANIE-AKTUALIZACJI.md.",
      "<b>Podpisywanie działań</b> – opcjonalne wymaganie, by akcje z panelu były podpisane kluczem przeglądarki (tryb audyt/wymagaj). Daje niezaprzeczalny ślad, kto co zrobił; klucz prywatny nie opuszcza przeglądarki.",
      "<b>Ciągłość pracy</b> – ile sekund czekać na mocniejsze urządzenia, zanim rój użyje mniejszego modelu; liczba kopii modelu klastra; <b>model awaryjny</b> na każdym urządzeniu; co robić z plikami, o których rój nie wie.",
      "<b>Konta użytkowników</b> – logowanie hasłem z innych urządzeń. Role: <b>podgląd</b> (tylko ogląda), <b>użytkownik</b> (czat, zadania), <b>operator</b> (urządzenia, narzędzia), <b>administrator</b> (wszystko, w tym instalacja programów i klucze).",
      "<b>Gdzie są przechowywane modele</b> – folder modeli każdego urządzenia, wolne miejsce na dysku i ile zajmują pobrane modele. <b>Przenieś do innego folderu</b> otwiera okno wyboru folderu (na samym komputerze) albo pokazuje inne dyski i karty pamięci z polem na ścieżkę; potem widać, ile trzeba skopiować i ile jest tam miejsca, a <b>Przenieś</b> rusza z postępem i przyciskiem <b>Anuluj</b>. Na ten sam dysk nic nie jest kopiowane; na inny – kopia obok jest sprawdzana plik po pliku i dopiero potem aplikacja przełącza się na nią, a stara znika. Przerwane przenosiny zostawiają modele tam, gdzie były. <b>Z powrotem do folderu aplikacji</b> przywraca folder domyślny. Na czas przenosin silnik jest zatrzymany, a urządzenie nie bierze zadań; przenosiny nie ruszą w trakcie pobierania modelu.",
      "<b>Gdzie są dane aplikacji</b> – ustawienia, stan roju, dzienniki i pamięć podręczna leżą w folderze danych aplikacji. Gdy katalog, z którego uruchomiono program, jest zapisywalny, dane trafiają obok programu (tryb przenośny, podfolder <code>dane</code>); gdy katalog instalacji jest tylko do odczytu (paczka systemowa, Android), używany jest katalog systemowy użytkownika. Modele, pobrane i wyniki są osobno i konfigurowalne, więc duży katalog modeli nie trafia obok programu. Dokładną ścieżkę aplikacja wypisuje przy starcie w dzienniku. Przy pierwszym uruchomieniu nowej wersji dane z poprzedniej lokalizacji kopiują się automatycznie, a modele zostają na miejscu.",
      "<b>Bezpieczeństwo</b> – szyfrowanie komunikacji między urządzeniami (TLS z certyfikatami roju), szyfrowanie dzielenia modelu, panel bez logowania na samym urządzeniu. Certyfikat roju możesz zainstalować w przeglądarce, żeby HTTPS nie ostrzegał.",
      "<b>Klucz roju</b> – główny sekret roju. Zmiana odłącza urządzenia, które go nie znają.",
      "<b>Wygląd</b> – własne tło panelu (zapisywane tylko w tej przeglądarce)."])}
    ${hgo("ustawienia", "Ustawienia")}` },

  { id: "ikona", t: "🔔 Ikona, powiadomienia i autostart", b: () => `
    ${hos("windows", hul(["Ikona w zasobniku obok zegara: najechanie kursorem pokazuje stan roju, zadania i obciążenie; dymki informują o ważnych zdarzeniach.", "Menu ikony: otwórz panel, aktualizuj to urządzenie / cały rój, odłącz od roju, zakończ.", "Autostart: zadanie Harmonogramu zadań uruchamiane po zalogowaniu i po połączeniu z siecią (z pytaniem o zgodę, jeśli tak ustawiono)."]))}
    ${hos("linux", hul(["Ikona w zasobniku (KDE, GNOME z rozszerzeniem AppIndicator, XFCE…) wymaga pakietu <code>python3-pyqt6</code>; najechanie pokazuje stan roju.", "Menu skrótu „I am THE SWARM” w menu programów: aktualizuj to urządzenie, aktualizuj cały rój, odłącz od roju.", "Usługa użytkownika: <code>systemctl --user status iamtheswarm</code>, dziennik: <code>journalctl --user -u iamtheswarm -f</code>."]))}
    ${hos("android", hul(["Stałe powiadomienie pokazuje stan roju, bieżące zadania i obciążenie; rozwiń je, żeby zobaczyć więcej.", "Osobne powiadomienia o ważnych zdarzeniach (kanał „Zdarzenia roju”).", "Po połączeniu z Wi‑Fi, w którym jest rój, aplikacja może zapytać o zgodę na uruchomienie (powiadomienie z przyciskami) albo uruchomić się sama – ustawisz to w Urządzenia → Zasoby i zachowanie.", "Wyłącz optymalizację baterii dla aplikacji, inaczej Android może ją usypiać."]))}
    ${hos("darwin", hul(["Panel otwiera się w przeglądarce; aplikacja dodaje się do rzeczy otwieranych po zalogowaniu.", "Powiadomienia o zgodzie na uruchomienie pokazuje okno systemowe."]))}` },

  { id: "problemy", t: "🩺 Rozwiązywanie problemów", b: () => `
    <details><summary><b>Nowe urządzenie nie widzi roju</b></summary>${hul(["Oba urządzenia w tej samej sieci (nie sieć gości, nie izolacja klientów Wi‑Fi w routerze).", "Zapora: zezwól aplikacji w sieci prywatnej (porty w dziale Sieć).", "Wpisz adres ręcznie: kod dołączenia zawiera adresy koordynatora."])}</details>
    <details><summary><b>„Nie znaleziono llama-server”</b></summary>${hul(["Aplikacje na Androida, Windows x64/ARM64, Linux x64 i macOS mają silnik wbudowany – zaktualizuj aplikację.", "Na innych architekturach zainstaluj llama.cpp w " + hgo("narzedzia", "Narzędzia → Programy") + " albo wskaż ścieżkę w ustawieniach urządzenia."])}</details>
    <details><summary><b>„Ten model nie rozumie obrazów”</b></summary><p>Model nie ma pliku <i>mmproj</i> (projektora obrazu). Pobierz model z kategorii Modele multimodalne razem z plikiem mmproj albo wybierz w czacie „🧠 rój dobiera model(e)”.</p></details>
    <details><summary><b>Załącznik „niedostępny” w starej rozmowie</b></summary><p>Plik został usunięty z roju albo rozmowa pochodzi z poprzedniego roju. Rozmowa działa dalej – brakujący plik jest pomijany. Przycisk „Wyczyść” zaczyna od nowa.</p></details>
    <details><summary><b>Android: „aplikacja może być szkodliwa”</b></summary><p>Ostrzeżenie Play Protect dla aplikacji spoza Sklepu Play z nieznanym podpisem i uprawnieniami (instalowanie aktualizacji, praca w tle, dostęp do plików). Wybierz <i>Więcej szczegółów → Zainstaluj mimo to</i>.</p></details>
    <details><summary><b>Android: „Aktualizacja nieudana … lookup github.com … connection refused”</b></summary><p>Wersje do 0.7.0 na Androidzie nie znajdowały adresów w internecie (brak ustawień DNS dla rdzenia). Od 0.7.1 aplikacja przekazuje rdzeniowi serwery DNS sieci. Jednorazowo zainstaluj 0.7.1 ręcznie (plik APK z kodu QR w „Dodaj urządzenie” albo ze strony wydań) – kolejne aktualizacje pójdą już z panelu.</p></details>
    <details><summary><b>Android: aktualizacja nie instaluje się na starą wersję</b></summary><p>Wersje podpisane innym kluczem wymagają jednorazowego odinstalowania aplikacji. Później aktualizacje instalują się normalnie.</p></details>
    <details><summary><b>Windows: SmartScreen blokuje uruchomienie</b></summary><p><i>Więcej informacji → Uruchom mimo to</i>. Aplikacja nie ma płatnego certyfikatu wydawcy.</p></details>
    <details><summary><b>Linux: po instalacji działa stara wersja</b></summary><p>Instalator zamyka stare procesy i restartuje usługę. Gdyby coś zostało: <code>pkill -f swarm-core; systemctl --user restart iamtheswarm</code>.</p></details>
    <details><summary><b>Instalacja programu nie powiodła się</b></summary>${hul(["Błąd pobierania z GitHuba – sprawdź internet urządzenia; GitHub ogranicza liczbę zapytań (spróbuj za godzinę).", "„nie ma gotowej wersji dla …” – dla tej architektury nie ma gotowych plików; użyj polecenia ręcznego podanego przy programie.", "Linux bez paczki aplikacji (.deb/.rpm) nie ma usługi systemowej – zainstaluj program poleceniem podanym w panelu."])}</details>` },
];

// =====================================================================
// SAMOUCZKI – krok po kroku, z przyciskami „zrób to teraz”
// =====================================================================
const TUTORIALS = [
  { id: "t-roj", t: "Pierwszy rój: komputer + telefon", lvl: "start", s: () => [
    "Zainstaluj aplikację na komputerze (Pomoc → Pierwsze kroki) i przejdź kreator – utworzy nowy rój, a komputer zostanie koordynatorem.",
    "Na komputerze otwórz " + hgo("urzadzenia", "Urządzenia") + " i kliknij <b>+ Dodaj urządzenie</b> " + hb("lub tutaj", "addDevice()") + ".",
    "W oknie wybierz system telefonu (Android – telefon) i zeskanuj <b>kod QR pobierania</b> aparatem telefonu – pobierze się właściwy APK.",
    "Zainstaluj APK, uruchom aplikację i w kreatorze naciśnij <b>Skanuj kod QR</b> – zeskanuj <b>kod QR roju</b>.",
    "Po kilku sekundach telefon pojawi się na " + hgo("pulpit", "Pulpicie") + ". Gotowe – oba urządzenia liczą razem."] },
  { id: "t-model", t: "Pobranie pierwszego modelu językowego", lvl: "start", s: () => [
    "Otwórz " + hgo("modele", "Modele") + " → <b>Hugging Face – wszystkie modele</b>.",
    "Wpisz np. <i>Bielik</i> (polski model) albo <i>Qwen3</i>, w filtrze formatu wybierz <b>GGUF</b>.",
    "Kliknij model, sprawdź <b>ocenę zaufania</b>, pobrania i opinie.",
    "Wybierz jeden plik – kwantyzację <b>Q4_K_M</b> – o rozmiarze do ~70% wolnego RAM urządzenia (np. model 7–8B ≈ 4,5–5 GB dla komputera z 8 GB).",
    "Wybierz urządzenie i kliknij <b>Pobierz</b>. Postęp zobaczysz na liście pobrań; model pojawi się w czacie automatycznie.",
    "Chcesz, żeby model był na kilku urządzeniach? W tabeli <b>Wszystkie modele w roju</b> ustaw liczbę kopii."] },
  { id: "t-producenci", t: "Model od wybranego producenta (Google, Meta, OpenAI…)", lvl: "start", s: () => [
    "Otwórz " + hgo("modele", "Modele") + " → <b>Modele producentów i aplikacji</b> → <b>Producenci</b> i wybierz firmę.",
    "Przy modelu zobaczysz zaufanie, pobrania i <b>znaczek cenzury</b> – najedź na niego po szczegóły.",
    "Oryginały producentów są zwykle w formacie dla kart graficznych. Kliknij <b>GGUF…</b>, żeby znaleźć wersję działającą w roju, i pobierz jeden plik (Q4_K_M).",
    "Modele Meta i Google wymagają akceptacji licencji na stronie modelu i <b>tokenu Hugging Face</b> (przycisk w wyszukiwarce Hugging Face)."] },
  { id: "t-muzyczne", t: "Modele dla YuE2 Studio, HOT-Step i innych aplikacji muzycznych", lvl: "AI", s: () => [
    "Otwórz " + hgo("modele", "Modele") + " → <b>Modele producentów i aplikacji</b> → <b>Aplikacje muzyczne</b>.",
    "Wybierz aplikację (ACE-Step, acestep.cpp, audio.cpp, HOT-Step, MiniMax Music 3, YuE, HeartMuLa) i przeczytaj opis – wymagania sprzętowe i licencję.",
    "<b>Pliki / pobierz</b> → <b>Pobierz całe repozytorium</b> na komputer, na którym działa aplikacja.",
    "W aplikacji (np. YuE2 Studio) wskaż folder Modele/&lt;autor&gt;__&lt;nazwa&gt; albo zrób z niej narzędzie roju (" + hgo("narzedzia", "Narzędzia") + ")."] },
  { id: "t-vision", t: "Model, który rozumie obrazy", lvl: "AI", s: () => [
    "W " + hgo("modele", "Modele") + " otwórz kategorię <b>Modele multimodalne → obraz + tekst</b>.",
    "Wybierz model GGUF z plikiem <b>mmproj</b> (np. Gemma 3, Qwen2.5-VL, SmolVLM). Pobierz <b>oba</b> pliki: model (np. Q4_K_M) i mmproj (np. f16) – najlepiej opcją pobrania wybranych plików do jednego folderu.",
    "W " + hgo("czat", "Czacie") + " dołącz obraz (📎 albo Ctrl+V) i zadaj pytanie. Model „auto” sam przełączy się na model multimodalny.",
    "Do przerobienia obrazu użyj trybu <b>🖼 Obraz</b> (samouczek „Obrazy z opisu”)."] },
  { id: "t-obrazy", t: "Obrazy z opisu i przeróbka zdjęć (stable-diffusion.cpp)", lvl: "Narzędzia", s: () => [
    "Otwórz " + hgo("narzedzia", "Narzędzia") + ", w sekcji <b>Programy</b> wybierz komputer i kliknij <b>⬇ Zainstaluj</b> przy <b>stable-diffusion.cpp</b>.",
    "Pobierz model: w " + hgo("modele", "Modele") + " wyszukaj np. <i>stable-diffusion-v1-5 GGUF</i>, <i>sd-turbo</i> albo <i>SDXL GGUF</i> i pobierz jeden plik .gguf lub .safetensors (SD 1.5 Q8 ≈ 1,7 GB – dobry na start).",
    "W <b>Dodaj narzędzie</b> wybierz to samo urządzenie i szablon <b>Obrazy (stable-diffusion.cpp)</b>, kliknij <b>+ Dodaj i dostosuj</b>; w parametrze <i>Model</i> ustaw domyślny model i zapisz.",
    "W " + hgo("czat", "Czacie") + " wybierz tryb <b>🖼 Obraz</b> i opisz obraz (najlepiej po angielsku, np. <i>a cozy cabin in snowy mountains, photo</i>).",
    "Przeróbka: w trybie 🖼 Obraz dołącz zdjęcie i opisz zmianę – narzędzie użyje go jako punktu wyjścia (siła przeróbki 0,6).",
    "Wynik pojawi się w czacie i w " + hgo("pliki", "Plikach") + "."] },
  { id: "t-whisper", t: "Zamiana nagrania na tekst (whisper.cpp)", lvl: "Narzędzia", s: () => [
    "W " + hgo("narzedzia", "Narzędzia → Programy") + " zainstaluj <b>whisper.cpp</b> (Windows: pobranie z GitHuba; Linux: <code>sudo apt install whisper.cpp</code>, jeśli dystrybucja go ma, albo kompilacja ze źródeł; macOS: Homebrew).",
    "Przy whisper.cpp kliknij <b>pobierz</b> przy modelu „base” (szybki) albo „small” (dokładniejszy).",
    "Dodaj narzędzie z szablonu <b>Transkrypcja (whisper.cpp)</b>.",
    "Uruchom: " + hb("▶ Uruchom narzędzie", "toolDialog(false)") + " → wybierz plik nagrania, język <i>pl</i>.",
    "Wynik: plik .txt i napisy .srt w " + hgo("pliki", "Plikach") + "."] },
  { id: "t-piper", t: "Czytanie tekstu na głos (Piper)", lvl: "Narzędzia", s: () => [
    "W " + hgo("narzedzia", "Narzędzia → Programy") + " zainstaluj <b>Piper</b> i pobierz polski głos (Gosia albo Darkman).",
    "Dodaj narzędzie z szablonu <b>Czytanie tekstu (Piper)</b>.",
    "Uruchom je, wklej tekst i wybierz głos – plik mowa.wav pojawi się w Plikach. Z API: <code>/v1/audio/speech</code>."] },
  { id: "t-muzyka", t: "Muzyka (ACE-Step, YuE)", lvl: "Narzędzia", s: () => [
    "Muzykę generują duże modele w Pythonie, które instaluje się ręcznie na mocnym komputerze (najlepiej z kartą graficzną).",
    "Zainstaluj <b>Python 3</b> i <b>Git</b> w " + hgo("narzedzia", "Narzędzia → Programy") + ".",
    "Zainstaluj ACE-Step według jego instrukcji (repozytorium ACE-Step na GitHubie) i przygotuj skrypt generujący, który przyjmuje opis, tekst, długość i folder wyjściowy.",
    "Dodaj narzędzie z szablonu <b>Muzyka (ACE-Step – skrypt Python)</b>; w polu <i>Folder roboczy</i> wpisz folder ze skryptem.",
    "W czacie wybierz tryb <b>🎵 Muzyka</b> – opis stylu trafi do narzędzia.",
    "YuE / własne studio z lokalnym API: użyj <b>Pustego szablonu</b> ze skryptem, który wysyła zapytanie do API studia i zapisuje wynik w {out}."] },
  { id: "t-wideo", t: "Wideo z opisu lub obrazu", lvl: "Narzędzia", s: () => [
    "Generowanie wideo wymaga bardzo mocnego komputera (zwykle karty graficznej z 12+ GB pamięci).",
    "Zainstaluj wybrany generator w Pythonie (np. Wan 2.x, LTX-Video) według jego instrukcji i przygotuj skrypt przyjmujący opis, opcjonalny obraz startowy, długość i folder wyjściowy.",
    "Dodaj narzędzie z szablonu <b>Wideo (własny skrypt)</b> i dostosuj argumenty do skryptu.",
    "W czacie wybierz tryb <b>🎬 Wideo</b>."] },
  { id: "t-multi", t: "Kilka modeli w jednym zadaniu", lvl: "AI", s: () => [
    "Pobierz co najmniej dwa modele (np. jeden do rozmowy, jeden do kodu) – mogą być na różnych urządzeniach.",
    "W " + hgo("czat", "Czacie") + " wybierz model <b>🧠 rój dobiera model(e)</b> – rój sam dopasuje model do pytania.",
    "Albo włącz <b>Zapytaj kilka modeli naraz</b> i wybierz modele oraz model łączący odpowiedzi.",
    "Odpowiedzi poszczególnych modeli rozwiniesz pod wiadomością."] },
  { id: "t-klaster", t: "Duży model na kilku urządzeniach", lvl: "AI", s: () => [
    "Upewnij się, że urządzenia mają włączone <b>Udostępniaj RAM innym</b> (Urządzenia → ustawienia → Dzielenie dużych modeli) – domyślnie tak.",
    "W " + hgo("modele", "Modele") + " → <b>🐝 Klaster modelu</b> wybierz duży model, urządzenie główne i pomocników.",
    "Plan pokaże podział pamięci i szacowaną prędkość. Kliknij <b>Włącz</b>.",
    "Czat z tym modelem będzie liczony na wszystkich wybranych urządzeniach. Najlepiej działa po kablu albo na szybkim Wi‑Fi 5/6."] },
  { id: "t-konta", t: "Konta, role i szyfrowanie", lvl: "Bezpieczeństwo", s: () => [
    "W " + hgo("ustawienia", "Ustawienia") + " → <b>Konta użytkowników</b> utwórz konto administratora z hasłem.",
    "Dodaj konta domowników z rolą <b>użytkownik</b> (czat, zadania) albo <b>podgląd</b>.",
    "W <b>Bezpieczeństwo</b> zostaw włączone szyfrowanie komunikacji (TLS) – wymaga wersji 0.5.0+ na wszystkich urządzeniach.",
    "Opcjonalnie wyłącz „Panel na samym urządzeniu bez logowania”, jeśli z komputera korzysta kilka osób."] },
  { id: "t-api", t: "Podłączenie innej aplikacji AI przez API", lvl: "AI", s: () => [
    "W " + hgo("api", "API") + " utwórz <b>klucz aplikacji</b>.",
    "W aplikacji (Open WebUI, Continue, SillyTavern…) wybierz dostawcę „OpenAI-compatible”, adres <code>http://ADRES:7700/v1</code> i klucz.",
    "Jako model wybierz <code>auto</code> albo konkretny model z listy.",
    "Test w terminalu: <code>curl http://ADRES:7700/v1/models -H \"Authorization: Bearer KLUCZ\"</code>."] },
  { id: "t-update", t: "Aktualizacja całego roju", lvl: "Utrzymanie", s: () => [
    "W " + hgo("urzadzenia", "Urządzenia") + " → <b>Aktualizacje</b> ustaw: <i>Nowa wersja – zapytaj o instalację</i>, <i>Przed instalacją – dokończ bieżące zadania</i>, modele – <i>działają dalej</i>.",
    "Gdy jest nowa wersja, na górze panelu pojawi się pasek. Otwórz " + hgo("urzadzenia", "Urządzenia") + " → <b>Aktualizacje</b>.",
    "Kliknij <b>Aktualizuj wszystkie</b> i potwierdź w oknie z pytaniem – rój aktualizuje urządzenia po kolei, każde najpierw kończy swoje zadania.",
    "Telefon zapyta o zgodę na instalację (Android wymaga potwierdzenia).",
    "Kanał (beta/stabilny) i automatyczną instalację ustawisz w " + hgo("ustawienia", "Ustawieniach") + "."] },
  { id: "t-rutyna", t: "Poranne podsumowanie (rutyna AI)", lvl: "Usługi", s: () => [
    "W " + hgo("uslugi", "Usługi") + " → <b>Rutyny AI</b> kliknij <b>+ Nowa rutyna</b>.",
    "Ustaw godzinę (np. 07:30) i dni, wybierz model i wpisz polecenie (np. „Przygotuj plan dnia i ciekawostkę”).",
    "Wynik zapisze się jako plik w Wyniki/Rutyny na wybranym urządzeniu."] },
  { id: "t-www", t: "Strona WWW z GitHuba", lvl: "Usługi", s: () => [
    "W " + hgo("uslugi", "Usługi") + " → <b>Strona WWW</b> wybierz urządzenie i zaznacz „Włącz stronę”.",
    "Wpisz adres repozytorium GitHub, gałąź i ewentualnie podfolder (np. dist).",
    "Strona zaktualizuje się sama po każdej zmianie w repozytorium (co kilka minut)."] },
  { id: "t-autostart", t: "Automatyczne uruchamianie i zgoda", lvl: "Urządzenia", s: () => [
    "W ustawieniach urządzenia (" + hgo("urzadzenia", "Urządzenia") + ") → <b>Po starcie lub połączeniu z Wi‑Fi</b> wybierz: zapytaj o zgodę, dołącz bez pytania albo nie uruchamiaj się samo.",
    "Przy „zapytaj” prośba pojawia się na samym urządzeniu (powiadomienie / okno) <b>i</b> na pasku w panelu koordynatora – zgodę możesz dać w jednym z tych miejsc.",
    "Opcja „zawsze zezwalaj” zapamiętuje urządzenie u koordynatora."] },
  { id: "t-wol", t: "Budzenie komputera przez sieć (Wake on LAN)", lvl: "Urządzenia", s: () => [
    "Włącz Wake on LAN w BIOS/UEFI komputera i w ustawieniach karty sieciowej (najlepiej połączenie kablowe).",
    "Gdy komputer jest wyłączony, w " + hgo("urzadzenia", "Urządzenia") + " kliknij przy nim <b>⏻ Obudź</b> albo użyj Sieć → Narzędzia sieciowe → Wake on LAN.",
    "Po starcie aplikacja dołączy do roju (zgodnie z ustawieniem autostartu)."] },
  { id: "t-odlacz", t: "Odłączenie urządzenia od roju", lvl: "Urządzenia", s: () => [
    "W " + hgo("urzadzenia", "Urządzenia") + " → <b>Zarządzaj</b> → <b>⛓ Odłącz od roju…</b> (albo z menu aplikacji na samym urządzeniu).",
    "Wybierz: <b>działaj dalej jako osobny rój</b> (urządzenie zakłada własny rój) albo <b>zakończ działanie</b> (aplikacja się zamyka i przy następnym starcie pokaże kreator).",
    "Jeśli odłączasz koordynatora, najpierw przekaże tę rolę innemu urządzeniu."] },
];

// =====================================================================
// widok zakładek
// =====================================================================
function helpOSBar() {
  const cur = helpOS();
  return `<div class="row" style="align-items:center;gap:6px;flex-wrap:wrap;margin-bottom:8px"><span class="small muted">Opisy dla systemu:</span>
    ${Object.entries(HELP_OS).map(([k2, v]) => `<button class="${k2 === cur ? "b" : "b2"}" style="padding:4px 10px" onclick="store.set('helpOS','${k2}');render(true)">${v}</button>`).join("")}</div>`;
}
function helpSearchBox(kind) {
  return `<input id="helpQ" placeholder="Szukaj w ${kind === "pomoc" ? "pomocy" : "samouczkach"}…" value="${esc(store.get("helpQ", ""))}" oninput="store.set('helpQ',this.value);helpFilter()" style="margin-bottom:10px">`;
}
function helpFilter() {
  const q = (store.get("helpQ", "") || "").toLowerCase().trim();
  document.querySelectorAll(".helpItem").forEach(el => {
    const hit = !q || el.textContent.toLowerCase().includes(q);
    el.style.display = hit ? "" : "none";
    if (q && hit && el.tagName === "DETAILS") el.open = true;
  });
}
function vHelp(kind) {
  if (kind === "informacje") { vInfo(); return; }
  const list = kind === "pomoc" ? HELP : TUTORIALS;
  const intro = kind === "pomoc"
    ? `<p class="muted small">Opis każdej części aplikacji. Przyciski „→” przenoszą do omawianego miejsca, a treść dopasowuje się do wybranego systemu.</p>`
    : `<p class="muted small">Samouczki krok po kroku dla wszystkich funkcji. Przyciski w krokach od razu otwierają właściwe miejsce w panelu.</p>`;
  const toc = list.map(x => `<a href="#" class="small" style="display:block;padding:3px 0;color:var(--acc2)" onclick="goTab('${kind}','${kind === "pomoc" ? "h-" + x.id : x.id}');return false">${esc(x.t)}</a>`).join("");
  const body = kind === "pomoc"
    ? HELP.map((x, i) => `<details class="card helpItem" id="h-${x.id}"${i === 0 ? " open" : ""} style="margin-bottom:10px"><summary style="cursor:pointer;font-weight:600;font-size:16px">${x.t}</summary><div style="margin-top:8px">${x.b()}</div></details>`).join("")
    : (() => { let grp = ""; return TUTORIALS.map(x => { const head = x.lvl !== grp ? `<h3 style="margin:16px 0 6px">${esc(x.lvl === "start" ? "Na początek" : x.lvl)}</h3>` : ""; grp = x.lvl;
        return head + `<details class="card helpItem" id="${x.id}" style="margin-bottom:10px"><summary style="cursor:pointer;font-weight:600">${esc(x.t)}</summary>${hsteps(x.s())}</details>`; }).join(""); })();
  $("#main").innerHTML = bannerHTML() + `<div class="row" style="align-items:flex-start;gap:14px">
    <div class="card" style="flex:0 0 240px;position:sticky;top:10px;max-height:85vh;overflow:auto"><h3>${kind === "pomoc" ? "Działy pomocy" : "Samouczki"}</h3>${toc}
      <div style="margin-top:10px">${kind === "pomoc" ? hgo("samouczki", "Samouczki") : hgo("pomoc", "Pomoc")}${hgo("informacje", "Informacje")}</div></div>
    <div style="flex:1;min-width:280px"><div class="card" style="margin-bottom:10px">${helpOSBar()}${helpSearchBox(kind)}${intro}</div>${body}</div></div>`;
  helpFilter();
}

// =====================================================================
// INFORMACJE – wersja programu i strona autora
// =====================================================================
async function vInfo() {
  let h = {}; try { h = await (await fetch("/api/hello")).json(); } catch (e) {}
  const st = S.state, upd = st.update || {}, ch = st.settings.updateChannel || "beta";
  const rel = ch === "stable" ? upd.stable : upd.beta;
  const ver = nodes().map(n => { const r = rep(n.id); return `<tr><td>${esc(n.name)}</td><td>${platIcon(n.platform)} · ${esc(n.arch)}</td><td>${esc((r && r.appVersion) || n.version || "—")}</td><td>${alive(n.id) ? '<span class="pill st-done">dostępne</span>' : '<span class="pill st-cancelled">rozłączone</span>'}</td></tr>`; }).join("");
  const bt = h.buildTime ? new Date(h.buildTime).toLocaleString("pl-PL") : "—";
  $("#main").innerHTML = bannerHTML() + `<div class="grid" style="grid-template-columns:repeat(auto-fill,minmax(340px,1fr))">
   <div class="card"><h3>I am THE SWARM</h3>
    <p>Klaster obliczeniowy z Twoich urządzeń – komputerów z Windows, Linuksem i macOS oraz telefonów z Androidem – połączonych przez Wi‑Fi.</p>
    <div class="kv small">
      <span>Wersja</span><span><b>${esc(h.version || "")}</b>${h.build ? ` (kompilacja ${esc(h.build)})` : ""}</span>
      <span>Zbudowano</span><span>${esc(bt)}</span>
      <span>To urządzenie</span><span>${esc(h.name || "")} · ${platIcon(h.platform || "")} · ${esc(h.arch || "")}</span>
      <span>Rodzaj instalacji</span><span>${esc({ deb: "paczka Linux (.deb/.rpm)", android: "aplikacja Android", windows: "aplikacja Windows", binary: "plik programu" }[h.kind] || h.kind || "")}</span>
      <span>Silnik LLM</span><span>llama.cpp${h.llama ? " " + esc(h.llama) : ""}</span>
      <span>Kanał aktualizacji</span><span>${ch === "stable" ? "stabilny" : "beta"}${rel ? ` · najnowsze: <a target="_blank" style="color:var(--acc2)" href="${esc(projectLink("/releases/tag/" + encodeURIComponent(rel.tag)))}">${esc(rel.tag)}</a>` : ""}</span>
      <span>Go</span><span>${esc(h.go || "")}</span></div></div>
   <div class="card"><h3>Autor i projekt</h3>
    <div class="kv small">
      <span>Autor</span><span><a target="_blank" style="color:var(--acc2)" href="${esc(projectLink())}">I am THE SWARM – strona projektu na GitHubie</a></span>
      <span>Repozytorium</span><span><a target="_blank" style="color:var(--acc2)" href="${esc(projectLink())}">I am THE SWARM</a></span>
      <span>Wydania</span><span><a target="_blank" style="color:var(--acc2)" href="${esc(projectLink("/releases"))}">wszystkie wersje i pliki do pobrania</a></span>
      <span>Zgłoś problem</span><span><a target="_blank" style="color:var(--acc2)" href="${esc(projectLink("/issues/new"))}">nowe zgłoszenie (issue)</a></span>
      <span>Bezpieczeństwo</span><span><a target="_blank" style="color:var(--acc2)" href="${esc(projectLink("/security/policy"))}">zasady zgłaszania luk</a></span></div>
    <p class="small muted" style="margin-top:10px">Rój działa w całości w Twojej sieci. Z internetu korzysta tylko przy sprawdzaniu aktualizacji (GitHub), pobieraniu modeli (Hugging Face) i programów (GitHub, menedżery pakietów).</p></div>
   <div class="card"><h3>Wersje urządzeń w roju</h3><div style="overflow:auto"><table><tr><th>Urządzenie</th><th>System</th><th>Wersja</th><th>Stan</th></tr>${ver}</table></div>
    <div style="margin-top:8px">${hgo("urzadzenia", "Aktualizacje", "updBox")}</div></div>
   <div class="card"><h3>Wykorzystane projekty</h3>
    <p class="small">Dziękujemy autorom: <b>llama.cpp</b> i <b>ggml</b> (silnik modeli), <b>stable-diffusion.cpp</b>, <b>whisper.cpp</b>, <b>Piper</b>, <b>FFmpeg</b>, <b>Podman</b>, <b>cloudflared</b>, <b>Hugging Face</b> (katalog modeli), <b>WebView2</b> (okno Windows), <b>Qt / PyQt</b> (ikona w zasobniku Linuksa). Każdy z nich ma własną licencję – programy instalowane przez rój pobierane są z oficjalnych wydań autorów.</p></div>
  </div>`;
}
