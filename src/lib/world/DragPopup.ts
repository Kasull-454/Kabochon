// The drag popup (not in niri, after Mouse Tiler's): while a window is dragged, a popup at the top of the screen offers
// where to put it. Three rows:
//   minimize, maximize, close, full screen
//   tile before the column in the middle of the screen, the floating sizes, tile after it
//   the desktops (and a new one): the window goes there tiled
// The popup takes no input (KWin keeps the pointer for the drag): DragPopup.qml draws it and says which button is under a
// point, ClientManager asks it on every pointer move and does the button's action when the drag ends over it.
namespace DragPopup {
    // the buttons, as DragPopup.qml names them
    export const minimize = "minimize";
    export const maximize = "maximize";
    export const close = "close";
    export const fullScreen = "fullscreen";
    export const previous = "prev";
    export const next = "next";
    export const floatPrefix = "float:";
    export const desktopPrefix = "desktop:";
    export const newDesktop = "desktop:new";

    // a floating size: each side a share of the work area (percent) or pixels
    export interface Size {
        width: Side;
        height: Side;
    }

    export interface Side {
        value: number;
        percent: boolean;
    }

    // what DragPopup.qml draws
    export interface Model {
        // the output the popup shows on, in global coordinates, and its work area there
        screen: { x: number, y: number, width: number, height: number };
        area: { x: number, y: number, width: number, height: number };
        // the floating sizes as shares of the work area, for the buttons' shapes
        sizes: { width: number, height: number }[];
        desktops: { name: string, current: boolean }[];
        // the window can be tiled (previous, next and the desktops make sense)
        canTile: boolean;
        // ms between the steps of previous and next while the pointer stays there
        repeatDelay: number;
    }

    // "40%x50%, 1200x800": the sizes that read; anything else is left out
    export function parseSizes(text: string): Size[] {
        const sizes: Size[] = [];
        for (const part of text.split(",")) {
            const m = part.trim().match(/^(\d+(?:\.\d+)?)\s*(%|px)?\s*[x×]\s*(\d+(?:\.\d+)?)\s*(%|px)?$/i);
            if (m === null) {
                continue;
            }
            const width = { value: parseFloat(m[1]), percent: m[2] === "%" };
            const height = { value: parseFloat(m[3]), percent: m[4] === "%" };
            if (width.value <= 0 || height.value <= 0 || (width.percent && width.value > 100) || (height.percent && height.value > 100)) {
                continue;
            }
            sizes.push({ width: width, height: height });
        }
        return sizes;
    }

    // a size in pixels for a work area, never bigger than it
    export function resolve(size: Size, area: { width: number, height: number }) {
        const side = (s: Side, total: number) => Math.round(Math.min(total, s.percent ? total * s.value / 100 : s.value));
        return { width: side(size.width, area.width), height: side(size.height, area.height) };
    }

    // a frame of this size in the middle of the work area
    export function centered(width: number, height: number, area: { x: number, y: number, width: number, height: number }) {
        return {
            x: Math.round(area.x + (area.width - width) / 2),
            y: Math.round(area.y + (area.height - height) / 2),
            width: width,
            height: height,
        };
    }

    // the desktop of a "desktop:N" button, "new" for the new desktop, null for another button
    export function desktopOf(id: string): number | "new" | null {
        if (id === newDesktop) {
            return "new";
        }
        if (!id.startsWith(desktopPrefix)) {
            return null;
        }
        const n = parseInt(id.substring(desktopPrefix.length), 10);
        return isNaN(n) ? null : n;
    }

    // the size of a "float:N" button, null for another button
    export function floatOf(id: string): number | null {
        if (!id.startsWith(floatPrefix)) {
            return null;
        }
        const n = parseInt(id.substring(floatPrefix.length), 10);
        return isNaN(n) ? null : n;
    }

    // the popup of one drag
    export interface State {
        client: ClientWrapper;
        // the window was tiled when the drag began (a floating window that is only moved is not centered)
        wasTiled: boolean;
        // the button under the pointer
        hover: string | null;
        // previous/next: the gap between columns the window goes to, as an index of `columns` (0: before the first)
        target: number | null;
        sizes: Size[];
        manager: SignalManager;
    }
}
