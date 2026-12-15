# RNDG Server

Jednoduchý HTTP server v Go, který čte bloky dat ze zdroje šumu `2G`, aplikuje na ně deterministickou posloupnost operací zadanou v URL cestě a vrací výsledek jako hexadecimální text (`text/plain`).

## Jak to funguje

Server otevře zdrojový soubor `2G` a při každém požadavku:

1. Zparsuje cestu ve formátu `/s<offset>[operace...]`.
2. Ověří, že `offset` spadá do povoleného rozsahu tak, aby šlo načíst celý blok (`chunkSize`, ve výchozím nastavení `10 MiB`).
3. Přečte data z `2G` pomocí `f.ReadAt` (bezpečné pro souběžné požadavky).
4. Provede zadané transformace v pořadí zleva doprava.
5. Zakóduje výsledek do hexadecimální podoby (`2 MB` textu pro `1 MB` blok) a odešle ho s hlavičkou `Cache-Control: public, max-age=31536000, immutable`.

## Formát URL

Cesta musí začínat prefixem `s` následovaným nezáporným celým číslem (offset v bajtech):

- `s<offset>` – počáteční pozice v souboru `2G`

Za offsetem může následovat nula nebo více operací (maximálně `256` operací na požadavek):

- `b` – obrácení pořadí bajtů v bufferu (`backwards`)
- `r<1..7>` – kruhová bitová rotace celého bufferu doleva o `1` až `7` bitů
- `x<1..255>` – bitový `XOR` každého bajtu se zadanou hodnotou `1` až `255`

Příklad:

```text
http://localhost:8080/s1504269958bx145x119x172br6br7x38x43x166x160bx125x124b
```

## Požadavky a spuštění

- Go (doporučeno 1.22+)
- Zdrojový soubor `2G` v pracovním adresáři (velikost alespoň `10 MiB`, v praxi `2147483648` bajtů)

Spuštění:

```bash
go run .
```

Nebo sestavení binárky:

```bash
go build -o rndg .
./rndg
```

> **Poznámka k portu 80:** Bindování na port `< 1024` může na Linuxu vyžadovat oprávnění `root` nebo nastavení capability `cap_net_bind_service` (případně změnu `listenAddr` v kódu na vyšší port, např. `:8080`).

## Příklad požadavku

```bash
curl -s "http://localhost:80/s598519651x211r5" | head -c 128
echo
```

## Stavové kódy

- `200 OK` – platný požadavek a vrácený hexadecimální výstup (`GET` nebo `HEAD`)
- `400 Bad Request` – neplatný formát cesty, offset mimo rozsah, chybný parametr operace nebo překročený limit operací
- `404 Not Found` – prázdná cesta nebo `/favicon.ico`
- `405 Method Not Allowed` – jiná HTTP metoda než `GET` a `HEAD`
- `500 Internal ServerError` – chyba při čtení ze zdrojového souborumxdpeep@ ~/DL ()
