# Scheda delle impostazioni di Kabochon

Inventario di tutto ciò che la pagina di impostazioni attuale (il KCM `kcm_kabochon`, ereditato da Kiri) mostra e
scrive, per portarlo nella finestra autonoma **Impostazioni di Kabochon** (Kabochon Settings) fatta con libchiyuki.

Le tabelle in fondo sono generate dagli stessi file da cui nasce la pagina attuale (`src/lib/config/definition.ts` e
`tools/gen_config_ui.py`): schede, gruppi, etichette e limiti sono quelli che l'utente vede oggi.

## In breve

| | |
|---|---|
| Chiavi di impostazione | **168** in `definition.ts`: 167 visibili + `hotkeyOverlayEntries` (scritta dalla scheda Scorciatoie) |
| Schede | 8: Disposizione, Focus e mouse, Animazioni, Aspetto, Gesti e overview, Regole delle finestre, Scorciatoie, Avanzate |
| Gruppi | 33 (escluse le Scorciatoie) |
| Tipi (delle 167 visibili) | 63 Bool, 52 String, 31 UInt, 4 Int, 11 Double, 6 Enum |
| Solo con gli effetti compilati (FX ●) | 75 chiavi: senza gli effetti C++ (versione KDE Store) non fanno nulla |
| Editor visuali su misura | 17 chiavi (curve, gesti, regole, liste) + 10 gradienti |
| Azioni con scorciatoia | **177**, ognuna con due campi (`key1_…`, `key2_…`) = 354 chiavi in più |

Tutto vive in **`~/.config/kwinrc`, gruppo `[Script-kabochon]`**. Il nome della chiave è quello delle tabelle.

## Come funziona la pagina attuale

- **Origine dei dati.** `definition.ts` definisce chiave, tipo e predefinito. `src/generators/config` ne ricava
  `main.xml` (lo schema KConfig) e `tools/gen_config_ui.py` ne ricava `package/contents/ui/config.ui` (la pagina Qt).
  In `gen_config_ui.py` la lista `FIELDS` dà a ogni chiave scheda, gruppo, etichetta, tooltip, unità e limiti.
- **La finestra.** `effect-cpp/config/KabochonConfig.cpp` è un `KCModule` che carica `config.ui`. Aggiunge un
  pulsante di ripristino per ogni riga e un "Ripristina pagina" per ogni scheda, e al posto dei campi di testo
  inserisce gli editor visuali (`swapInEditor`, righe 1217–1241).
- **Apertura.** Meta+/ (`settings-toggle`) e la hotkey overlay passano per l'effetto `kabochon_decorations`, che avvia
  `kcmshell6 kwin/effects/configs/kcm_kabochon` (`DecorationsEffect.cpp:1630`). Lo script riconosce la finestra dalla
  classe `kcm_kabochon` (`src/lib/world/Clients.ts:80`, `package/contents/ui/main.qml:661`) e la chiude alla seconda
  pressione.
- **Salvataggio** (`KabochonConfig::save`):
  1. scrive le chiavi in kwinrc;
  2. chiama `org.kde.KWin /Effects reconfigureEffect` per i 5 effetti (`kabochon_decorations`, `_motion`, `_swipe`,
     `_overview`, `_desktop_switch`), perché KConfigLoader non manda notifiche (`effect-cpp/common/ReconfigureEffects.h`);
  3. aggiorna la copia di sicurezza `~/.config/kabochon-settings-backup`, oppure la svuota se il gruppo è vuoto dopo
     un ripristino voluto (`effect-cpp/common/SettingsBackup.h`).

  Lo script KWin invece si accorge da solo: `ConfigWatcher.qml` osserva il file kwinrc e ricarica dopo 400 ms.
- **D-Bus della pagina.** Registra `org.kde.kabochon.Settings`, oggetto `/Settings`, metodo `showShortcut(action)`.
  La hotkey overlay lo usa per portare in primo piano la finestra già aperta sulla scorciatoia scelta.
- **Altro nella pagina:**
  - "Importa config di niri…" (Avanzate) lancia `niri2kabochon --json` e riempie i campi;
  - la scheda Scorciatoie legge e scrive anche kglobalaccel;
  - le righe FX sono marcate `kabochonEffectOnly`, e la versione Store le toglie (`tools/store-config-ui.mjs`).

## Cosa serve per la finestra libchiyuki

libchiyuki (`kirigo`) ha già lo scheletro giusto: `kirigo.Settings` con `SettingsSection` (una voce nella barra
laterale per ogni scheda), `FormLayout` con `Form.Section` (gruppo) e `Form.Row` (riga), e la pagina "Informazioni".
MyGO fornisce `Switch`, `NumberInput`, `Select`, `RadioGroup`, `ColorWell`/`ColorPicker`, `TextInput`, `TextArea`
e `Slider`, che bastano per 140 chiavi su 167.

Mancano invece:

1. **Scrittura di kwinrc.** `kde.ReadConfig("kwinrc")` legge già con la cascata, ma `kde.WritePref` scrive solo in
   `chiyukiappsrc`. Serve un `kde.WriteConfig(file, group, key, value)` generico, oppure si passa da `kwriteconfig6`.
   Attenzione all'escape KConfig dei valori su più righe (regole JSON, `gestureBinds`, `pointerBinds`: `\n`).
2. **Dopo il salvataggio** bisogna rifare quello che fa `save()`: `reconfigureEffect` sui 5 effetti via D-Bus e
   l'aggiornamento di `kabochon-settings-backup`.
3. **Un solo schema, non due.** Invece di ricopiare a mano 167 righe in Go, conviene aggiungere a
   `gen_config_ui.py` un'uscita JSON (chiave, tipo, predefinito, scelte, scheda, gruppo, etichetta, tooltip, limiti,
   unità, FX, editor) e incorporarla nell'app. Lo script `inventory.py` usato per questa scheda fa già quasi questo.
4. **Agganci da spostare sulla nuova app:**
   - il comando di avvio in `DecorationsEffect.cpp:1630`;
   - la classe della finestra in `Clients.ts:80` e `main.qml:661`, che deve riconoscere l'app-id della nuova app;
   - il servizio D-Bus `org.kde.kabochon.Settings /Settings showShortcut`;
   - `X-KDE-ConfigModule` in `package/metadata.json`, se il KCM viene tolto da Impostazioni di sistema.
5. **Gli editor su misura** (vedi sotto): sono la parte di lavoro più grossa, da rifare in MyGO.

### Editor su misura da rifare

| Editor (C++) | Chiavi | Formato del valore |
|---|---|---|
| `KabochonAnimEditor` (curva + anteprima) | 7 `anim*` | `ease-out-expo 150`, `spring 1 800 0.0001`, `off`… |
| `KabochonGestureEditor` | `gestureBinds` | una riga per gesto: `<mod>+<dita>+<trigger>=<azione>[@passo]` |
| `KabochonPointerEditor` | `pointerBinds` | una riga: `Meta+WheelScrollDown=desktop-next@150` |
| `KabochonWindowRules` (schede JSON) | `windowRules` | array JSON come la `window-rule` di niri |
| `KabochonOverrides` | `desktopLayouts`, `outputOverrides` | JSON: nome → `layout`, `backdropColor`, `hotCorners` |
| `ClassListEditor` | `floatClasses`, `tileClasses` | una classe/regex per riga |
| `ColumnWidthEditor` | `columnWidthRules` | una riga `classe=larghezza` |
| `NameListEditor` | `namedDesktops`, `desktopBindNames` | nomi separati da virgola |
| (campo di testo oggi) | 10 `*Gradient` | gradiente CSS-like; qui basta un editor semplice |

I colori sono stringhe (`#RRGGBB[AA]`, nome CSS o ruolo dello schema Plasma come `accent`, `highlight 20%`): un
`ColorWell` da solo non basta, serve anche un campo di testo per i ruoli.

### Scorciatoie

177 azioni divise in gruppi: Focus 33, Move 31, Desktop 25, Window 19, Screen 19, Width 12, Scroll 10, Height 8,
Column 5, Overview 3, Kabochon 2, altre 10. Le definisce `src/lib/keyBindings/definition.ts`, con i tasti
predefiniti. Ogni azione ha `key1_<nome>` e `key2_<nome>` in kwinrc (i trattini diventano `_`). Un tasto scritto lì
vince su kglobalaccel, e `none` lascia l'azione senza tasto. La pagina attuale mostra anche cosa c'è in kglobalaccel
e permette di scegliere quali azioni compaiono nella hotkey overlay (`hotkeyOverlayEntries`).

## Tutte le chiavi, per scheda

Colonne: **Etichetta attuale** è quella in inglese della pagina di oggi (va tradotta); **FX ●** = funziona solo con
gli effetti compilati; **Widget libchiyuki** è la proposta. Le righe `RadioGroup` dello stesso gruppo sono un'unica
scelta salvata come più Bool. I predefiniti lunghi sono abbreviati.

### Disposizione (Layout): 26 chiavi


**Gaps**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `gapsInnerHorizontal` | Between columns | UInt | 16 | 0–999 px |  | `NumberInput` |
| `gapsInnerVertical` | Between windows | UInt | 16 | 0–999 px |  | `NumberInput` |

**Outer gaps**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `gapsOuterTop` | Top | UInt | 16 | 0–999 px |  | `NumberInput` |
| `gapsOuterBottom` | Bottom | UInt | 16 | 0–999 px |  | `NumberInput` |
| `gapsOuterLeft` | Left | UInt | 16 | 0–999 px |  | `NumberInput` |
| `gapsOuterRight` | Right | UInt | 16 | 0–999 px |  | `NumberInput` |

**Column width**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `defaultColumnWidth` | Default width | String | 50% |  |  | `TextInput` |
| `presetWidths` | Preset widths | String | 33.333%, 50%, 66.667% |  |  | `TextInput` |
| `columnWidthStep` | Key step | UInt | 10 | 1–100 % |  | `NumberInput` |
| `columnWidthSet` | Widths to set | String | — |  |  | `TextInput` |

**Window height**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `presetHeights` | Preset heights | String | 33.333%, 50%, 66.667% |  |  | `TextInput` |
| `windowHeightSet` | Heights to set | String | — |  |  | `TextInput` |
| `windowHeightStep` | Key step | UInt | 10 | 1–100 % |  | `NumberInput` |
| `verticalResizeStep` | Fine key step | UInt | 32 | 1–999 px |  | `NumberInput` |

**Centering**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `scrollingLazy` | Focused column | Bool | true |  |  | `RadioGroup` (una voce) |
| `scrollingCentered` | Always center it | Bool | false |  |  | `RadioGroup` (una voce) |
| `scrollingOnOverflow` | Center it when columns overflow | Bool | false |  |  | `RadioGroup` (una voce) |
| `scrollingGrouped` | Center all visible columns | Bool | false |  |  | `RadioGroup` (una voce) |
| `centerGridWhenFits` | Center all columns when they fit | Bool | false |  |  | `Switch` |
| `alwaysCenterSingleColumn` | Always center a single column | Bool | false |  |  | `Switch` |
| `maximizeSingleColumn` | Make a single column full width | Bool | false |  |  | `Switch` |

**Scrolling**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `manualScrollStep` | Scroll key distance | UInt | 200 | 1–99999 px |  | `NumberInput` |

**Windows**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `tabbedColumnsByDefault` | New columns are tabbed | Bool | false |  |  | `Switch` |
| `tileMaximized` | Keep maximized windows in the grid | Bool | true |  |  | `Switch` |
| `tileFullScreen` | Keep full-screen windows in the grid | Bool | true |  |  | `Switch` |
| `reMaximize` | Restore maximized and full-screen sta… | Bool | false |  |  | `Switch` |

### Focus e mouse (Focus & Mouse): 16 chiavi


**Focus**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `focusFollowsMouse` | Focus follows mouse | Bool | false |  |  | `Switch` |
| `focusFollowsMouseModifier` | Only while holding | Enum | off | off, Meta, Alt, Ctrl, Shift | ● | `Select` |
| `focusFollowsMouseMaxScroll` | Max scroll | UInt | 100 | 0–100 % |  | `NumberInput` |
| `followMinVisiblePercent` | Scroll only if hidden | UInt | 0 | 0–100 % |  | `NumberInput` |
| `edgeScroll` | Scroll at the screen edges | Bool | false |  |  | `Switch` |
| `edgeScrollInner` | Also at edges between screens | Bool | false |  |  | `Switch` |
| `edgeScrollDelay` | Edge delay | UInt | 250 | 0–5000 ms |  | `NumberInput` |
| `edgeScrollRepeat` | Edge repeat | UInt | 450 | 50–5000 ms |  | `NumberInput` |
| `cursorFollowsFocus` | Cursor follows keyboard focus | Bool | false |  |  | `Switch` |
| `skipSwitcher` | Hide tiled windows from Alt+Tab | Bool | false |  |  | `Switch` |

**Mouse wheel and buttons**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `pointerBinds` | — | String | 12 righe (Meta+rotella → desktop/colo… |  | ● | **su misura** (editor tasti del mouse) |
| `middleDragScroll` | Mod+middle drag scrolls the view | Bool | true |  | ● | `Switch` |
| `tabIndicatorWheelSwitches` | Scroll on the tab indicator switches … | Bool | false |  | ● | `Switch` |

**Dragging windows**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `untileOnDrag` | Float a window when it is dragged | Bool | true |  |  | `Switch` |
| `dropToTile` | Tile a window where it is dropped | Bool | true |  |  | `Switch` |
| `resizeNeighborColumn` | Resize the neighbouring column too | Bool | false |  |  | `Switch` |

### Animazioni (Animations): 11 chiavi


**Closing windows**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `closeRelayoutDelay` | Delay before the gap closes | UInt | 0 | 0–5000 ms |  | `NumberInput` |

**All animations**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `animationsOff` | Turn off all animations | Bool | false |  | ● | `Switch` |
| `animationsSlowdown` | Slow down by | Double | 1.0 | 0.0–100.0 x | ● | `NumberInput` decimale / `Slider` |

**Windows**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `animWindowOpen` | Window opens | String | ease-out-expo 150 |  | ● | **su misura** (editor curva) |
| `animWindowClose` | Window closes | String | ease-out-quad 150 |  | ● | **su misura** (editor curva) |
| `animWindowMovement` | Windows move | String | spring 1 800 0.0001 |  | ● | **su misura** (editor curva) |
| `animWindowResize` | Windows resize | String | spring 1 800 0.0001 |  | ● | **su misura** (editor curva) |

**View and desktops**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `animHorizontalViewMovement` | View scrolls | String | spring 1 800 0.0001 |  | ● | **su misura** (editor curva) |
| `animWorkspaceSwitch` | Desktop switch | String | spring 1 1000 0.0001 |  | ● | **su misura** (editor curva) |
| `desktopSwitchSlideWallpaper` | Slide the wallpaper with the desktops | Bool | true |  | ● | `Switch` |
| `animOverviewOpenClose` | Overview opens and closes | String | spring 1 800 0.0001 |  | ● | **su misura** (editor curva) |

### Aspetto (Appearance): 58 chiavi


**Windows**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `hideTitlebars` | Hide title bars of tiled windows | Bool | true |  |  | `Switch` |
| `tiledState` | Tell tiled windows they are tiled (sq… | Bool | true |  |  | `Switch` |
| `cornerRadius` | Corner radius | UInt | 0 | 0–99 px | ● | `NumberInput` |
| `offScreenOpacity` | Off-screen opacity | UInt | 100 | 0–100 % |  | `NumberInput` |

**Focus ring**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `focusRingEnabled` | Show a focus ring around the focused … | Bool | true |  |  | `Switch` |
| `focusRingWidth` | Width | UInt | 4 | 0–99 px |  | `NumberInput` |
| `focusRingUseAccent` | Use the Plasma accent color | Bool | false |  |  | `Switch` |
| `focusRingActiveColor` | Active color | String | #7fc8ff |  |  | `ColorWell` + testo |
| `focusRingInactiveColor` | Inactive color | String | #505050 |  | ● | `ColorWell` + testo |
| `focusRingUrgentColor` | Urgent color | String | #9b0000 |  | ● | `ColorWell` + testo |
| `focusRingActiveGradient` | Active gradient | String | — |  | ● | **su misura** (gradiente) |
| `focusRingInactiveGradient` | Inactive gradient | String | — |  | ● | **su misura** (gradiente) |
| `focusRingUrgentGradient` | Urgent gradient | String | — |  | ● | **su misura** (gradiente) |

**Border**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `borderEnabled` | Show a border around every window | Bool | false |  |  | `Switch` |
| `borderWidth` | Width | UInt | 4 | 0–99 px |  | `NumberInput` |
| `borderUseAccent` | Use the Plasma accent color | Bool | false |  |  | `Switch` |
| `borderActiveColor` | Active color | String | #ffc87f |  |  | `ColorWell` + testo |
| `borderInactiveColor` | Inactive color | String | #505050 |  |  | `ColorWell` + testo |
| `borderUrgentColor` | Urgent color | String | #9b0000 |  | ● | `ColorWell` + testo |
| `borderActiveGradient` | Active gradient | String | — |  | ● | **su misura** (gradiente) |
| `borderInactiveGradient` | Inactive gradient | String | — |  | ● | **su misura** (gradiente) |
| `borderUrgentGradient` | Urgent gradient | String | — |  | ● | **su misura** (gradiente) |

**Tab indicator**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `tabIndicatorEnabled` | Show the tab indicator next to tabbed… | Bool | true |  |  | `Switch` |
| `tabIndicatorStyle` | Style | Enum | indicator | indicator, tabs, attached | ● | `Select` |
| `tabIndicatorBarHeight` | Tab bar height | UInt | 28 | 12–99 px | ● | `NumberInput` |
| `tabIndicatorBarPosition` | Tab bar position | Enum | top | top, left | ● | `Select` |
| `tabIndicatorBarColors` | Tab bar colors | Enum | window | window, header | ● | `Select` |
| `tabIndicatorHideWhenSingleTab` | Hide it when the column has one window | Bool | false |  |  | `Switch` |
| `tabIndicatorPosition` | Position | Enum | left | left, right, top, bottom |  | `Select` |
| `tabIndicatorWidth` | Thickness | UInt | 4 | 1–99 px |  | `NumberInput` |
| `tabIndicatorGap` | Gap to column | Int | 5 | 0–99 px |  | `NumberInput` |
| `tabIndicatorLength` | Length | Double | 0.5 | 0.05–1.0 |  | `NumberInput` decimale / `Slider` |
| `tabIndicatorPlaceWithinColumn` | Place it inside the column | Bool | false |  |  | `Switch` |
| `tabIndicatorGapsBetweenTabs` | Gap between tabs | UInt | 0 | 0–99 px |  | `NumberInput` |
| `tabIndicatorCornerRadius` | Corner radius | UInt | 0 | 0–99 px |  | `NumberInput` |
| `tabIndicatorActiveColor` | Active color | String | — |  |  | `ColorWell` + testo |
| `tabIndicatorInactiveColor` | Inactive color | String | — |  |  | `ColorWell` + testo |
| `tabIndicatorTitleActiveColor` | Active title color | String | — |  | ● | `ColorWell` + testo |
| `tabIndicatorTitleInactiveColor` | Inactive title color | String | — |  | ● | `ColorWell` + testo |
| `tabIndicatorUrgentColor` | Urgent color | String | — |  | ● | `ColorWell` + testo |
| `tabIndicatorActiveGradient` | Active gradient | String | — |  | ● | **su misura** (gradiente) |
| `tabIndicatorInactiveGradient` | Inactive gradient | String | — |  | ● | **su misura** (gradiente) |
| `tabIndicatorUrgentGradient` | Urgent gradient | String | — |  | ● | **su misura** (gradiente) |

**Shadow**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `shadowEnabled` | Draw window shadows | Bool | false |  | ● | `Switch` |
| `shadowSoftness` | Softness | UInt | 30 | 0–999 px | ● | `NumberInput` |
| `shadowSpread` | Spread | Int | 5 | -999–999 px | ● | `NumberInput` |
| `shadowOffsetX` | Offset X | Int | 0 | -999–999 px | ● | `NumberInput` |
| `shadowOffsetY` | Offset Y | Int | 5 | -999–999 px | ● | `NumberInput` |
| `shadowColor` | Color | String | #00000077 |  | ● | `ColorWell` + testo |
| `shadowInactiveColor` | Inactive color | String | — |  | ● | `ColorWell` + testo |
| `shadowDrawBehindWindow` | Draw behind the window too | Bool | false |  | ● | `Switch` |
| `shadowUnderTiled` | Shadows stay under tiled windows | Bool | false |  | ● | `Switch` |

**Insert hint**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `insertHintEnabled` | Show the insert hint | Bool | true |  | ● | `Switch` |
| `insertHintUseAccent` | Use the Plasma accent color | Bool | false |  | ● | `Switch` |
| `insertHintColor` | Color | String | #7fc8ff80 |  | ● | `ColorWell` + testo |
| `insertHintGradient` | Gradient | String | — |  | ● | **su misura** (gradiente) |

**Background**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `backgroundColor` | Desktop color | String | — |  | ● | `ColorWell` + testo |
| `fullscreenBackdropColor` | Behind full screen | String | #000000 |  | ● | `ColorWell` + testo |

### Gesti e overview (Gestures & Overview): 34 chiavi


**Touchpad**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `gestureBinds` | Gesture binds | String | 3 dita: scorri vista / cambia desktop… |  | ● | **su misura** (editor dei gesti) |
| `touchscreenGestures` | Use the gestures on a touchscreen too | Bool | false |  | ● | `Switch` |
| `gestureDiscreteThreshold` | Swipe threshold | UInt | 100 | 1–10000 units | ● | `NumberInput` |
| `gestureScroll` | Scroll the columns with a three-finge… | Bool | true |  |  | `Switch` |
| `gestureScrollInvert` | Natural scrolling | Bool | false |  |  | `Switch` |
| `gestureScrollStep` | Swipe distance | UInt | 1920 | 1–99999 px |  | `NumberInput` |
| `gestureSettleDuration` | Settle time | UInt | 250 | 0–5000 ms |  | `NumberInput` |
| `gestureDesktopSwitch` | Switch desktops with a three-finger v… | Bool | true |  |  | `Switch` |
| `gestureOverview` | Open the overview with a four-finger … | Bool | true |  | ● | `Switch` |

**Hot corners**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `hotCorner` | Hot corners open the overview | Bool | true |  | ● | `Switch` |
| `hotCornerTopLeft` | Top-left corner | Bool | true |  | ● | `Switch` |
| `hotCornerTopRight` | Top-right corner | Bool | false |  | ● | `Switch` |
| `hotCornerBottomLeft` | Bottom-left corner | Bool | false |  | ● | `Switch` |
| `hotCornerBottomRight` | Bottom-right corner | Bool | false |  | ● | `Switch` |

**Overview**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `overviewZoom` | Zoom | Double | 0.5 | 0.0–1.0 | ● | `NumberInput` decimale / `Slider` |
| `overviewBackdropColor` | Backdrop color | String | #262626 |  | ● | `ColorWell` + testo |
| `overviewBackdropBlur` | Blurred wallpaper behind the desktops… | Bool | false |  | ● | `Switch` |
| `overviewBackdropBlurRadius` | Wallpaper blur radius | UInt | 48 | 0–64 px | ● | `NumberInput` |
| `overviewDesktopCornerRadius` | Desktop corner radius | UInt | 0 | 0–256 px | ● | `NumberInput` |
| `overviewWindowIcons` | Show app icons on windows | Bool | false |  | ● | `Switch` |
| `overviewWindowTitles` | Window titles | Enum | off | off, hover, always | ● | `Select` |
| `overviewMinimap` | Show a desktop minimap at the right edge | Bool | false |  | ● | `Switch` |

**Desktop shadow**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `overviewShadowEnabled` | Draw desktop shadows in the overview | Bool | true |  | ● | `Switch` |
| `overviewShadowSoftness` | Softness | Double | 40 | 0–1024 px | ● | `NumberInput` decimale / `Slider` |
| `overviewShadowSpread` | Spread | Double | 10 | -1024–1024 px | ● | `NumberInput` decimale / `Slider` |
| `overviewShadowOffsetX` | Offset X | Double | 0 | -999–999 px | ● | `NumberInput` decimale / `Slider` |
| `overviewShadowOffsetY` | Offset Y | Double | 10 | -999–999 px | ● | `NumberInput` decimale / `Slider` |
| `overviewShadowColor` | Color | String | #00000050 |  | ● | `ColorWell` + testo |

**Edge scrolling while dragging**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `dndEdgeViewScrollTriggerWidth` | Side width | Double | 30 | 0–65535 px |  | `NumberInput` decimale / `Slider` |
| `dndEdgeViewScrollDelay` | Side delay | UInt | 100 | 0–65535 ms |  | `NumberInput` |
| `dndEdgeViewScrollMaxSpeed` | Side max speed | Double | 1500 | 0–1000000 px/s |  | `NumberInput` decimale / `Slider` |
| `dndEdgeWorkspaceSwitchTriggerHeight` | Top/bottom height | Double | 50 | 0–65535 px | ● | `NumberInput` decimale / `Slider` |
| `dndEdgeWorkspaceSwitchDelay` | Top/bottom delay | UInt | 100 | 0–65535 ms | ● | `NumberInput` |
| `dndEdgeWorkspaceSwitchMaxSpeed` | Top/bottom max speed | Double | 1500 | 0–1000000 px/s | ● | `NumberInput` decimale / `Slider` |

### Regole delle finestre (Window Rules): 4 chiavi


**Simple rules**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `floatClasses` | Always float | String | — |  |  | **su misura** (lista di classi) |
| `tileClasses` | Always tile | String | — |  |  | **su misura** (lista di classi) |
| `columnWidthRules` | Column width | String | — |  |  | **su misura** (lista classe→larghezza) |

**JSON rules**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `windowRules` | Rules | String | 16 regole (plasmashell, krunner, PiP…) |  |  | **su misura** (editor regole JSON) |

### Avanzate (Advanced): 18 chiavi


**Stacking order**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `tiledKeepBelow` | Tiled windows | Bool | true |  |  | `RadioGroup` (una voce) |
| `floatingKeepAbove` | Floating windows | Bool | false |  |  | `RadioGroup` (una voce) |
| `noLayering` | Do not change it | Bool | false |  |  | `RadioGroup` (una voce) |

**Window state**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `rememberColumnWidth` | Remember column width per app | Bool | false |  |  | `Switch` |
| `closeFocusLastActive` | Focus the last active neighbour when … | Bool | false |  |  | `Switch` |
| `closeFocusFullWidth` | Prefer a neighbour filling the screen… | Bool | false |  |  | `Switch` |

**Hotkey overlay**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `hotkeyOverlaySkipAtStartup` | Do not show the hotkey overlay at sta… | Bool | true |  |  | `Switch` |
| `hotkeyOverlayHideNotBound` | Hide actions without a key in the hot… | Bool | false |  |  | `Switch` |

**Desktops**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `dynamicDesktops` | Dynamic desktops | Bool | true |  |  | `Switch` |
| `emptyDesktopAboveFirst` | Keep an empty desktop above the first… | Bool | false |  |  | `Switch` |
| `desktopAutoBackAndForth` | Go back when switching to the current… | Bool | false |  |  | `Switch` |
| `namedDesktops` | Named desktops | String | — |  |  | **su misura** (lista di nomi) |
| `desktopLayouts` | Layout per desktop | String | — |  |  | **su misura** (editor override) |
| `outputOverrides` | Settings per output | String | — |  |  | **su misura** (editor override) |
| `desktopBindNames` | Names for shortcuts | String | — |  |  | **su misura** (lista di nomi) |
| `tiledDesktops` | Tiled desktops | String | .* |  |  | `TextInput` |

**Import niri config**

| Chiave | Etichetta attuale | Tipo | Predefinito | Limiti / scelte | FX | Widget libchiyuki |
|---|---|---|---|---|---|---|
| `niriConfigEnabled` | Use this niri config | Bool | false |  |  | `Switch` |
| `niriConfig` | — | String | — |  |  | `TextArea` |

