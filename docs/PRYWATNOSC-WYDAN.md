# Prywatność kodu i wydań

Projekt nie umieszcza w kodzie lokalnych nazw użytkowników ani identyfikatorów kont osobistych. Metadane pakietów używają nazwy I am THE SWARM.

Aktualizator identyfikuje repozytorium po niezmiennym identyfikatorze numerycznym GitHub. Bieżący adres jest uzyskiwany z API i sprawdzany przed pobraniem aktualizacji. Weryfikacji SHA-256 i istniejącego mechanizmu podpisów nie wyłączono. Nazwa właściciela nadal może być widoczna w odpowiedzi GitHub i w adresie otwieranym w przeglądarce: nie jest wpisana na stałe do aplikacji.

## Kontrola przed wydaniem

Workflow budowania sprawdza kod oraz pakiety przed publikacją. Domyślnie odrzuca utrwalony identyfikator bieżącego właściciela repozytorium. Dodatkowe identyfikatory (np. lokalne nazwy użytkowników) można podać jako sekret repozytorium `SWARM_FORBIDDEN_IDENTIFIERS`, oddzielając je przecinkiem lub nową linią. Nie zapisuj ich w plikach projektu. Kontrola uwzględnia kodowanie UTF-8 i UTF-16 oraz pliki wewnątrz obsługiwanych archiwów i pakietów.

Lokalnie ustaw odpowiednie zmienne w środowisku procesu, a następnie wykonaj:

```sh
python3 scripts/check-private-identifiers.py --source .
python3 scripts/check-private-identifiers.py --artifacts dist
```

Dla gotowych pakietów DEB/RPM/instalatorów Windows wymagane są odpowiednio dpkg-deb, rpm/rpm2cpio i innoextract. Nie publikuj plików, których kontrola nie została zakończona.

Archiwum wcześniejszych opisów: [RELEASE-HISTORY.md](RELEASE-HISTORY.md). Usunięcie wydania lub tagu nie usuwa automatycznie wszystkich starych commitów, klonów i kopii pobranych przez użytkowników.
