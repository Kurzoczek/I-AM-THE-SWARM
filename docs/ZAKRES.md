# Zakres: rdzeń vs rozszerzenia

Notatka z przeglądu seniora (grudzień 2026). Projekt robi dużo – to zaleta i ryzyko. Rzecz nie w tym, by ciąć funkcje, tylko by wiedzieć, co jest rdzeniem (musi być solidne i przetestowane), a co rozszerzeniem (może się psuć, nie kładąc reszty).

## Rdzeń (tu stawiamy poprzeczkę najwyżej)

- **Rój**: konsensus/koordynator, dołączanie, stan i jego trwałość, migracje formatu.
- **Planista i zadania**: przydział, przenoszenie po awarii, dzierżawy.
- **Model AI**: wczytywanie silnika, czat, API zgodne z OpenAI/Ollama.
- **Aktualizacje**: podpis, etapowe wdrożenie, rollback (jedyny komponent nieodwracalny).
- **Bezpieczeństwo i uwierzytelnianie**: jeden model, bramki, maskowanie sekretów.

To ma testy (golden, symulacja 50 awarii, testy bezpieczeństwa, fuzz) i bramkę w CI.

## Rozszerzenia (wygodne, ale nie mogą kłaść rdzenia)

Pamięć roju (RAG), generowanie muzyki/wideo, hosting strony www, narzędzia sieciowe, rutyny, LoRA. Każde powinno dać się wyłączyć i nie zatrzymywać reszty, gdy padnie.

## Zasady na przyszłość

1. Nowa funkcja najpierw jako rozszerzenie – do rdzenia awansuje, gdy jest przetestowana i naprawdę potrzebna wszędzie.
2. Już dobrze wycięte: usługi w kontenerach i NAS (grudzień 2026). Ten instynkt kontynuuj – lepiej mniej rzeczy działających pewnie niż dużo działających czasem.
3. Każde rozszerzenie: przełącznik wł/wył i odporność na własną awarię (nie wywala rdzenia).
4. Przed dodaniem kolejnej dużej funkcji spytaj: czy to pogłębia rdzeń, czy tylko poszerza? Poszerzanie ma koszt utrzymania na zawsze.
