# Prywatność kodu i wydań

Projekt nie umieszcza w kodzie lokalnych nazw użytkowników ani identyfikatorów kont osobistych. Metadane pakietów używają nazwy I am THE SWARM.

Aktualizator identyfikuje repozytorium po niezmiennym identyfikatorze numerycznym GitHub. Bieżący adres jest uzyskiwany z API i sprawdzany przed pobraniem aktualizacji. Weryfikacji SHA-256 i istniejącego mechanizmu podpisów nie wyłączono. Nazwa właściciela nadal może być widoczna w odpowiedzi GitHub i w adresie otwieranym w przeglądarce: nie jest wpisana na stałe do aplikacji.

## Kontrola przed wydaniem

Workflow budowania sprawdza kod oraz pakiety przed publikacją. Domyślnie odrzuca utrwalony identyfikator bieżącego właściciela repozytorium. Dodatkowe identyfikatory (np. lokalne nazwy użytkowników) można podać jako sekret repozytorium `SWARM_FORBIDDEN_IDENTIFIERS`, oddzielając je przecinkiem lub nową linią. Nie zapisuj ich w plikach projektu. Kontrola uwzględnia UTF-8 oraz UTF-16 LE/BE (także ciągi na nieparzystych offsetach w binariach), pełne Unicode casefold, normalizację zgodności NFKD i pliki wewnątrz obsługiwanych archiwów i pakietów. Sekwencje Unicode zachowują kolejność kanoniczną również na granicach odczytów. Skaner nie tłumaczy nazw ani nie utożsamia dowolnych podobnych znaków z różnych alfabetów: takie warianty należy dodać do sekretu. Długie, nieprawidłowe sekwencje znaków łączących mogą spowodować przerwanie kontroli zamiast pominięcia danych. Bardzo krótkie identyfikatory oraz normalizacja zgodności mogą powodować fałszywe alarmy; preferuj pełne, charakterystyczne nazwy. Kontrola Unicode plików binarnych jest bardziej kosztowna niż proste porównanie bajtów.

Lokalnie ustaw odpowiednie zmienne w środowisku procesu, a następnie wykonaj:

```sh
python3 scripts/check-private-identifiers.py --source .
python3 scripts/check-private-identifiers.py --artifacts dist
```

Pakiety DEB i RPM są kontrolowane przy użyciu dpkg-deb i rpm/rpm2cpio. Instalatory Windows testujemy na jednorazowych maszynach zgodnej architektury z rzeczywistą instalacją, kontrolą metadanych i porównaniem plików z paczką ZIP. Przed publikacją ponownie sprawdzane są SHA-256 instalatora oraz ZIP względem zapisanej kontroli tej instalacji. Narzędzie innoextract pozostaje opcją do lokalnego testowania zgodnych starszych instalatorów. Nie publikuj plików, których kontrola nie została zakończona.

Archiwum wcześniejszych opisów: [RELEASE-HISTORY.md](RELEASE-HISTORY.md). Usunięcie wydania lub tagu nie usuwa automatycznie wszystkich starych commitów, klonów i kopii pobranych przez użytkowników.
