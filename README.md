# Solstice Study — Windows PC Desktop App

A standalone Windows 10/11 desktop executable (`SolsticeStudy.exe`) for Solstice Study — featuring frosted-glass draggable & 8-direction resizable study widgets, 4 seasonal Day/Dusk/Night living worlds, Web Audio Lo-Fi & 6-layer soundscapes, bilingual English/Chinese editorial dictionary & 3D flashcards, achievements & scene relics, environment-paired OpenRouter AI companion, and a physics-driven Study Pet.

## Download for Windows PC

- **Direct download:** [SolsticeStudy.exe (v1.0.0)](https://github.com/caichun442/solstice-study-pc/releases/latest/download/SolsticeStudy.exe)
- **All releases:** [GitHub Releases](https://github.com/caichun442/solstice-study-pc/releases)

### Running on Windows
1. Download **`SolsticeStudy.exe`** and double-click it — no installer or extra files required.
2. If Windows SmartScreen shows *"Windows protected your PC"* on first launch (unsigned binary), click **More info → Run anyway**.
3. Your streaks, XP, achievements, Vocab Vault, Study Pet, uploaded audio, and OpenRouter API key are stored persistently in `%AppData%\SolsticeStudy\WebView2`.

### Keyboard Shortcuts
- `Space` — Start / Pause Study Timer
- `M` — Toggle Sound Deck (Music & Soundscapes)
- `D` — Toggle Lexicon (Bilingual Dictionary, Vocab Vault & Flashcards)
- `P` — Toggle Study Pet Panel
- `A` — Toggle Solstice AI Companion
- `Z` — Toggle Zen Mode (`Esc` to exit)

## Build from Source (Go 1.24+)

```bash
go run github.com/tc-hib/go-winres@latest make --in winres.json --arch amd64
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o SolsticeStudy.exe .
```

Looking for the iPhone / Safari web app version? See **[solstice-study-iphone](https://github.com/caichun442/solstice-study-iphone)** or open **[https://caichun442.github.io/solstice-study-iphone/](https://caichun442.github.io/solstice-study-iphone/)**.
