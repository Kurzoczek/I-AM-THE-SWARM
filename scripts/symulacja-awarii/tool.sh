#!/bin/sh
# test tool: $1 = mode, writes into $2 (output folder)
mode="$1"; out="$2"; mkdir -p "$out"
case "$mode" in
  ok) echo "10%"; sleep 1; echo "wynik" > "$out/wynik.txt"; echo "100%";;
  fail) echo "coś poszło źle" >&2; exit 7;;
  slow) for i in $(seq 1 120); do echo "$i%"; sleep 1; done;;
  spam) head -c 30000000 /dev/zero | tr '\0' 'a' | fold -w 200;;
  weird) echo x > "$out/zażółć gęślą jaźń ✓ [1] (kopia).txt";;
  many) for i in $(seq 1 300); do echo $i > "$out/f$i.txt"; done;;
  *) echo "nieznany tryb $mode"; exit 2;;
esac
