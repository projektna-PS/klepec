# Klepec

Projektna naloga pri predmetu **Porazdeljeni sistemi**.

## Opis projekta

Klepec je distribuirana spletna storitev za pogovor z velikim jezikovnim modelom, zasnovana po vzoru klepetalnikov, kot so ChatGPT, Claude in Gemini.

Uporabniki se lahko registrirajo, vodijo pogovor z jezikovnim modelom in se pozneje vrnejo ter nadaljujejo pogovor. Vsak uporabnik ima en pogovor, ki se hrani v shrambi. Uporabnik lahko pogovor tudi ponastavi in začne znova.

Projekt razvijava v programskem jeziku **Go**. Za komunikacijo med posameznimi vozlišči in odjemalcem uporabljava **gRPC**, za izvajanje jezikovnega modela pa knjižnico **llama-go**.

## Arhitektura

Storitev je sestavljena iz treh vrst strežniških vozlišč:

- **Gateway (prehod)** – vstopna točka za odjemalce. Upravlja seznam aktivnih inferenčnih strežnikov in uporabnikom določa strežnik, na katerega se povežejo.
- **Inference (inferenčni strežnik)** – izvaja jezikovni model in obdeluje uporabniška sporočila.
- **Storage (shramba)** – hrani uporabnike, zgodovino pogovorov in podatke o porabi žetonov.

Poleg strežniških komponent projekt vključuje tudi odjemalca, prek katerega uporabniki komunicirajo s storitvijo.

## Tehnologije

- Go
- gRPC
- Protocol Buffers
- llama-go / llama.cpp
- GGUF jezikovni model

## Struktura projekta

```text
klepec/
├── cmd/
│   ├── gateway/       # Zagon Gateway strežnika
│   ├── inference/     # Zagon inferenčnega strežnika
│   ├── storage/       # Zagon shrambe
│   └── client/        # Zagon odjemalca
├── internal/
│   ├── gateway/       # Implementacija Gateway
│   ├── inference/     # Implementacija inferenčnega strežnika
│   └── storage/       # Implementacija shrambe
├── proto/             # gRPC / Protocol Buffers definicije
├── go.mod
├── README.md
└── .gitignore
```

## Trenutno stanje razvoja

Projekt je v začetni fazi razvoja.

Trenutno:
- ustvarjen je Go modul;
- pripravljena je osnovna struktura map;
- vzpostavljen je GitHub repozitorij;
- pripravljen je prvi testni program za zagon Gateway komponente.

## Zagon

Za zagon testnega Gateway programa:

```bash
go run ./cmd/gateway
```

Trenutno se izpiše:

```text
Klepec Gateway
```

## Razvoj

Projekt razvijava postopoma. Predvideni naslednji koraki so:

1. Definicija gRPC vmesnikov v datoteki `.proto`.
2. Implementacija shrambe.
3. Implementacija prehoda.
4. Implementacija inferenčnih strežnikov.
5. Povezava z jezikovnim modelom.
6. Implementacija odjemalca.
7. Testiranje delovanja in odpornosti na odpovedi vozlišč.

## Navodila

Podrobna specifikacija projektne naloge je v datoteki `navodila.md` oziroma v uradnih navodilih predmeta.

**Rok oddaje:** 20. 1. 2027.
# klepec
Distribuirano spletna storitev Klepec po vzoru že kar nekaj časa mrtvega spletnega sogovornika Petra Klepca, ki uporabnikom omogoča pogovor z velikim jezikovnim modelom, podobno kot storitve ChatGPT, Claude ali Gemini, le v manjšem obsegu.
