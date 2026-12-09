# Modele z dostępem do internetu — propozycja

To nie jest jeszcze wdrożona funkcja. Wersja produkcyjna powinna działać jako osobne narzędzie roju i mieć jawny przełącznik.

## Źródła

1. SearXNG pod adresem podanym w ustawieniach (osobny serwer).
2. DuckDuckGo HTML jako rezerwowy wariant bez klucza API.
3. Brave Search API jako opcjonalna konfiguracja z kluczem użytkownika.

## Bezpieczny przepływ

- wywołanie narzędzia przez llama-server/tool calling z `--jinja`;
- lista domen i schemat wyników kontrolowany przez rdzeń;
- pobieranie strony z limitem rozmiaru i czasem;
- ekstrakcja tekstu i streszczenie;
- filtrowanie zapytań i danych osobowych przed wysłaniem do zewnętrznego silnika;
- przechowywanie źródeł i daty pobrania w wyniku;
- osobny przełącznik w czacie i API;
- blokada domyślnego wyszukiwania bez zgody użytkownika;
- log zdarzenia z zapytaniem, źródłem i użytym środkiem prywatności.
