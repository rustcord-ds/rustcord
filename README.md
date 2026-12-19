# rustcord

Fast native **Discord** desktop alternative (`VRonGitHub/RustCord`, **`v0.4.50`**) powered by **Rust** and `egui` with zero Electron runtime or bundled Chromium process. Keeps memory usage around **100 MB RAM** during daily chat, media channels, and voice calls while supporting **Rencord** plugins and drop-in custom themes.

<p align="center">
<img width="510" height="602" alt="images1" src="https://github.com/user-attachments/assets/9a098813-25eb-4a7e-9ec6-b062cf8f4c2c" />
<img width="1280" height="720" alt="images2" src="https://github.com/user-attachments/assets/2e969bc8-192b-43f3-8e86-85d62796bcf2" />

## Native egui Footprint and Rencord Extensions
- **Low-memory desktop engine**: launches near-instantly and holds steady around 100 MB RAM even across active GIF and video threads.
- **Custom themes and Rencord plugins**: supports instant theme switching, emoji/GIF pickers, rich profile popouts, and native context menus across Windows, Linux, and macOS.

<p align="center">
<img width="1280" height="720" alt="images3" src="https://github.com/user-attachments/assets/89b55462-d3e5-4eff-bfe2-c7118f476011" />
<img width="520" height="495" alt="images5" src="https://github.com/user-attachments/assets/b663d143-4785-440f-9b38-2c7673e9ce55" />
<img width="745" height="690" alt="images4" src="https://github.com/user-attachments/assets/bfeccb5b-04ce-4a93-9e4f-6b8d42b33bdc" />

## Go Companion CLI for Memory and Theme Profiles
1. Inspect active RAM budgets and validate built-in Rencord theme presets using [`main.go`](files/cmd/rustcord-ctl/main.go), [`budget.go`](files/internal/memguard/budget.go), and [`themes.go`](files/internal/rencord/themes.go).
2. Run locally with `go run ./cmd/rustcord-ctl -rss 92 -theme ferris-dark`.

<p align="center">
<img width="325" height="430" alt="images6" src="https://github.com/user-attachments/assets/300bbda0-37ee-40a1-a513-756d0e7ef999" />

<img width="245" height="550" alt="images7" src="https://github.com/user-attachments/assets/ce6b4e09-aee1-430a-b43d-422c1f5d81b3" />
<img width="1200" height="675" alt="images8" src="https://github.com/user-attachments/assets/3a83e6ff-208f-4472-bddc-1c5ee7e0793e" />
