# Dotfiles - Aura Setup

This repository contains my dotfiles configured with one theme (Aura's accents on a blue-slate background, orange instead of purple) across Neovim, tmux, and Ghostty.

## Features

- **Neovim**: a local colorscheme (`nvim/local/aura.nvim`)
- **Tmux**: the same colours, a plugin-free status bar at the top with pill tabs
- **Ghostty**: Aura theme with the blue-slate background and orange accent, Geist Mono

## Installation

Use [GNU Stow](https://www.gnu.org/software/stow/) to symlink these configurations:

```bash
# Install individual packages
stow nvim     # Symlinks ~/.config/nvim
stow tmux     # Symlinks ~/.tmux.conf
stow ghostty  # Symlinks ~/.config/ghostty

# Or install all at once
stow */
```

## Prerequisites

### Neovim
- Install [lazy.nvim](https://github.com/folke/lazy.nvim) plugin manager
- The Aura colorscheme lives in this repo, nothing to install

### Tmux
- tmux 3.4 or newer; no plugins or plugin manager needed

### Ghostty
- Install [Ghostty terminal](https://mitchellh.com/ghostty)
- Install the GeistMono Nerd Font (`brew install --cask font-geist-mono-nerd-font`, or from [Nerd Fonts](https://www.nerdfonts.com/font-downloads))

## Theme Details

All configurations use the same palette:
- Background: `#1c212c` (blue slate)
- Primary accent: `#ff9e64` (orange, where Aura has purple)
- Other accents from Aura: green `#61ffca`, amber `#ffca85`, pink `#f694ff`, blue `#82e2ff`
- To change a colour: `nvim/local/aura.nvim/lua/aura/palette.lua` and the `@colour` lines in `tmux/.tmux.conf`

## Customization

Each configuration file is well-commented and can be easily customized:
- `nvim/local/aura.nvim` - Neovim colorscheme and status line colours
- `tmux/.tmux.conf` - Tmux configuration and theme
- `ghostty/config` - Ghostty terminal settings

## Key Bindings

### Tmux (Colemak layout optimized)
- Prefix: `Ctrl-s`
- Split horizontal: `prefix + -`
- Split vertical: `prefix + _`
- Navigate panes: `prefix + h/j/k/l`

### Ghostty
- New window: `Cmd+n`
- New tab: `Cmd+t`
- Copy: `Cmd+c`
- Paste: `Cmd+v`
- Font size: `Cmd++` / `Cmd+-` / `Cmd+0`

Enjoy your beautiful, consistent development environment! 🎨