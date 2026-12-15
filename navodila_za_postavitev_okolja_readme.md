# Navodila za postavitev okolja in prevajanje (`klepec` + `llama-go`)

Ta dokument vsebuje vse ukaze, potrebne za lokalno nastavitev odvisnosti `llama-go` (prek CGO), prevajanje knjižnice `llama.cpp` in prenos testnega jezikovnega modela `Qwen3-1.7B-Q8_0.gguf`.

---

## 1. Namestitev sistemskih orodij za prevajanje

Knjižnica `llama-go` za prevajanje C++ jedra (`llama.cpp` in `ggml`) zahteva osnovna prevajalska orodja in `cmake`. Če teh orodij nimaš, se bo postopek ustavil z napako `Error 127` (`cmake: not found`).

```bash
sudo apt update && sudo apt install -y build-essential cmake
```

Preveri, ali sta orodji pravilno nameščeni:

```bash
cmake --version
g++ --version
```

---

## 2. Kloniranje `llama-go` s podmoduli

Ukaz `go get` prenese le Go ovojnico brez C++ izvorne kode v podmodulu `llama.cpp`. Zato je treba repozitorij ročno klonirati s stikalom `--recurse-submodules` v delovno mapo (npr. `~/PS`):

```bash
cd ~/PS
git clone --recurse-submodules https://github.com/liminalpurple/llama-go
cd llama-go
```

Preveri, da podmodul `llama.cpp` ni prazen:

```bash
ls -la llama.cpp
```

---

## 3. Prevajanje statične knjižnice (`libbinding.a`)

V mapi `~/PS/llama-go` prevedi C++ del knjižnice v statične arhive. Stikalo `CMAKE_ARGS="-DLLAMA_OPENSSL=OFF"` prepreči napake pri povezovanju, če na sistemu ni nameščene razvojne knjižnice OpenSSL.

```bash
cd ~/PS/llama-go
CMAKE_ARGS="-DLLAMA_OPENSSL=OFF" make libbinding.a
```

*(Opomba: Prevajanje traja nekaj minut. Če je bil prejšnji poskus prevajanja prekinjen zaradi napake, pred ponovnim zagonom počisti delno zgrajeno mapo z `rm -rf build`.)*

Preveri, da so nastale statične knjižnice (`libbinding.a`, `libllama.a`, `libggml.a`):

```bash
ls -lh ~/PS/llama-go/libbinding.a ~/PS/llama-go/libllama.a ~/PS/llama-go/libggml.a
```

---

## 4. Prenos jezikovnega modela (GGUF)

V mapo projekta `~/PS/klepec` prenesi izbrani model v formatu GGUF s spletne strani Hugging Face (stikalo `-c` omogoča nadaljevanje prenosa v primeru prekinitve):

```bash
cd ~/PS/klepec
wget -c https://huggingface.co/Qwen/Qwen3-1.7B-GGUF/resolve/main/Qwen3-1.7B-Q8_0.gguf
```

Preveri velikost prenesene datoteke (~1,71 GB):

```bash
ls -lh Qwen3-1.7B-Q8_0.gguf
```

---

## 5. Nastavitev `.gitignore`

Velike datoteke modelov (`.gguf`) ne sodijo v Git repozitorij. Pred prvim dodajanjem datotek v Git poskrbi, da so prezrte:

```bash
cd ~/PS/klepec
echo "*.gguf" >> .gitignore
git add .gitignore
```

---

## 6. Nastavitev spremenljivk okolja in prevajanje projekta `klepec`

Ker Go prevajalnik (prek CGO) potrebuje pot do prevedenih datotek `.a` in zaglavij (`.h`), pred vsakim zagonom `go build` ali `go run` v terminalu nastavi `LIBRARY_PATH` in `C_INCLUDE_PATH`:

```bash
cd ~/PS/klepec
export LIBRARY_PATH=~/PS/llama-go
export C_INCLUDE_PATH=~/PS/llama-go
```

Posodobi Go odvisnosti (ko je `llama-go` uvožen v `.go` kodi) in preveri prevajanje celotnega projekta:

```bash
go mod tidy
go build ./...
```

Če se `go build ./...` zaključi brez izpisa napak (`undefined symbol` ali `library not found`), je okolje uspešno pripravljeno.