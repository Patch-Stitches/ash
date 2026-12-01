# Acid Sheets [A.Sh] — Terminal Spreadsheet Editor
This is a fork of [Vex-TUI from CodeOne45](https://github.com/CodeOne45/vex-tui). This program had hardcoded themes so I forked it to create new ones, along with some small changes.
Check [How to make a theme](#How-to-Create-a-Theme) at the end of the readme, feel free to fork this and create your own.

### Instalation

```bash
git clone https://github.com/Patch-Stitches/ash
cd ash
make build
sudo mv ash /usr/local/bin/
```

---

## 📖 Usage

```bash
ash data.xlsx                    # open Excel file
ash report.csv                   # open CSV (delimiter auto-detected)
ash data.csv -d ';'              # explicit semicolon delimiter
ash data.tsv -d '\t'             # tab-separated
ash file.xlsx --theme nord       # start with a specific theme
ash --help                       # show all options
```

---

## Keyboard Shortcuts

### Navigation

| Key | Action |
|---|---|
| `↑↓←→` / `hjkl` | Move cursor |
| `PgUp` / `PgDn` or `Ctrl+U/D` | Scroll page |
| `Home` / `End` or `0` / `$` | First / last column |
| `gg` / `G` | Top / bottom of file |
| `Tab` / `Shift+Tab` | Next / previous sheet |
| `Ctrl+G` | Jump to cell (`A100`, `500`, `10,5`) |

### Data & Analysis

| Key | Action |
|---|---|
| `f` | Filter rows — `>100`, `<=50`, `=exact`, `text` |
| `W` | Data profile — types, nulls, unique counts, stats |
| `s` / `S` | Sort column ascending / descending |
| `u` | Unsort — restore original order |
| `Ctrl+R` | Toggle freeze header row |
| `/` | Search cells and formulas |
| `n` / `N` | Next / previous search result |
| `Esc` | Clear filter / search / selection |

### Editing

| Key | Action |
|---|---|
| `i` | Enter edit mode |
| `Tab` / `Shift+Tab` | Save and move right / left |
| `Ctrl+S` | Save file |
| `Esc` | Cancel edit |
| `x` | Delete cell content |
| `dd` / `dc` | Delete row / column |
| `o` / `O` | Insert row / column |
| `c` / `C` | Copy cell / row |
| `p` | Paste |
| `Ctrl+J` / `Ctrl+L` | Fill down / right (requires selection) |
| `Ctrl+A` | Apply formula to range (requires selection) |

### View

| Key | Action |
|---|---|
| `>` / `<` | Widen / narrow column |
| `Ctrl+F` | Toggle formula display |
| `t` | Change theme |
| `?` | Toggle help |

### Visualization

| Key | Action |
|---|---|
| `V` | Start / finish range selection |
| `v` | Open chart (requires selection) |
| `1` / `2` / `3` / `4` | Bar / Line / Sparkline / Pie |
| `p` | Export chart as PNG image (inside chart view) |

### File

| Key | Action |
|---|---|
| `Ctrl+S` | Save |
| `Ctrl+Shift+S` | Save as |
| `e` | Export to CSV or JSON |
| `q` | Quit (press twice if unsaved) |

---

### Formula Engine

**Arithmetic:** `=A1+B1`, `=C1*D1/E1`, `=B2-B1`

**15+ built-in functions:**

| Function | Description |
|---|---|
| `SUM(A1:A10)` | Sum a range |
| `AVERAGE(B1:B20)` / `AVG(...)` | Average values |
| `COUNT(C1:C50)` | Count numbers |
| `MAX(D1:D100)` / `MIN(...)` | Find extremes |
| `IF(A1>100,"High","Low")` | Conditional logic |
| `CONCAT(A1," ",B1)` / `CONCATENATE(...)` | Join text |
| `UPPER(A1)` / `LOWER(A1)` | Change case |
| `LEN(A1)` | Text length |
| `ROUND(A1,2)` | Round to decimals |
| `ABS(A1)` / `SQRT(A1)` / `POWER(2,8)` | Math functions |

Auto-recalculates on every edit. Formula references auto-adjust when applied to a range.

## Dark Themes
| Themes  | Changes | Color |
| ------------- | ------------- | ------------- |
| `Crimson Sheets` | There is blood on your Sheets | Red |
| `Red Sand` | Lost in the sands of time | Yellow |
| `Purple Mist` | Disapear in the midnight mist | Purple |
| `Eldritch Tomes` | Channel the old ones | Green |
| `Sludge Pool` | Dive into the Acid Sludge | Green |
| `Mystic Night` | Hear the night wisper spells | Purple |

## Light Themes
Still in the making...

---

## How to Create a Theme
To create a theme  I would suggest editing the existing ones since adding new themes may break the theme selector.

1 - Clone this repo to your desired location:
```
git clone https://github.com/Patch-Stitches/ash
```

2 - Edit the following files:
| File Location  | Changes | 
| ------------- | ------------- |
| `/internal/theme/theme.go` | Colors (Start in line 26) |
| `/internal/app/view.go` | Theme changer labels (Start in line 475) |
| `/internal/app/update.go` | Theme Updater (Start in line 554) |

3 - Make the build and move it to your usr/local/bin:
```
make build
sudo mv ash /usr/local/bin/
```

---

Forked from [`CodeOne45 (Vex - TUI)`](https://github.com/CodeOne45/vex-tui)

I do not take credit for any of the original code and functionality of the program, this fork is only to add a couple of tweaks to the existing program.

## **Additions:**
- Changed dark themes
- Changed default command (from "vex" to "ash")

## **Planed Additions**
- Change light themes
- Change UI labels
- Tweak shortcuts
