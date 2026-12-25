# Solstice Study

A zero-dependency, browser-native personal study sanctuary featuring tactile frosted-glass surfaces, 4 interactive seasonal Day/Dusk/Night living worlds, a Web Audio Lo-Fi & Soundscape music deck, a bilingual English/Chinese editorial dictionary, study-time achievements & unlockable scene relics, an environment-paired OpenRouter AI companion, resizable draggable widgets, and a physics-driven interactive Study Pet.

## Quick Start

1. **Recommended:** Double-click `launch.bat` to start the built-in Windows PowerShell local server (`http://localhost:8765/`) and open Solstice Study automatically (supports YouTube embeds, IndexedDB local music persistence, and full `localStorage`).
2. **Direct Open:** You can also open `index.html` directly in Chrome, Edge, or Firefox.

## OpenRouter AI Setup

1. Click the **⚙** gear icon inside the **Solstice AI** panel.
2. Paste your personal OpenRouter API key (`sk-or-v1-...`). It is saved strictly in your browser's `localStorage` and sent only to `openrouter.ai`.
3. Choose a preset model or enter any custom OpenRouter model ID.

## Keyboard Shortcuts

- `Space` — Start / Pause Study Timer
- `M` — Toggle Sound Deck (Music & Soundscapes)
- `D` — Toggle Lexicon (English + 中文释义 Dictionary, Vocab Vault & Flashcards)
- `P` — Toggle Study Pet Panel (Dog, Cat, Turtle, Parrot)
- `A` — Toggle Solstice AI Companion
- `Z` — Toggle Zen Mode (hide panels to explore the living world)
- `Esc` — Exit Zen Mode

## Project Structure

- `index.html` — Application shell
- `launch.bat` / `launch.ps1` — One-click zero-dependency local HTTP launcher
- `css/` — Atmosphere tokens, frosted-glass & grain textures, spatial layout, component styles
- `js/storage.js` — `localStorage` state & IndexedDB local audio persistence
- `js/theme-engine.js` — 48-state Atmosphere Token Engine (`Scene × Season × TimeOfDay`)
- `js/workspace.js` — Draggable & 8-direction resizable widget manager
- `js/world/` — 4 illustrated living Canvas scenes, seasonal particle physics, interactive props & relics
- `js/audio/` — Web Audio Lo-Fi synthesizer, 6-layer ambient mixer, local audio & YouTube player
- `js/timer.js` — Drift-resistant Pomodoro / Deep 50 / Custom / Flow timer & task list
- `js/achievements.js` — Scholar XP ranks, 22 milestones & 6 unlockable living scene relics
- `js/dictionary.js` — Bilingual English/中文 Lexicon, Vocab Vault & 3D Flashcards
- `js/ai-chat.js` — Environment-paired streaming OpenRouter AI companion
- `js/pet.js` — Physics-driven roaming, pettable, feedable & grabbable Study Pet
- `js/app.js` — Application bootstrap & shortcuts
