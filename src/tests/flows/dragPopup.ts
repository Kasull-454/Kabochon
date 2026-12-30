// The drag popup (not in niri, after Mouse Tiler's: DragPopup.ts) and centering a window that a drag leaves floating.
// The popup's buttons are where the test says: `popupAt` makes the top 60 px of the screen the given button.

function dragPopupConfig() {
    const config = getDefaultConfig();
    config.untileOnDrag = true;
    config.dropToTile = true;
    config.centerGridWhenFits = false;
    config.dragPopup = true;
    return config;
}

// the test's popup: `button` under the pointer while it is above y = 60, nothing elsewhere
function popupAt(button: () => string | null) {
    setDragPopupHitForTests((x, y) => y < 60 ? button() : null);
}

function withPopup(f: () => void) {
    try {
        f();
    } finally {
        setDragPopupHitForTests(() => null);
    }
}

// a pointer move that KWin reports (the mock sometimes moves the frame without the signal)
function reportMove(window: MockKwinClient) {
    window.frameGeometryChanged.fire(window.frameGeometry);
}

const toPopup = new MockQmlPoint(0, -280); // from y = 300 to 20, past niri's 256 px: the window leaves the grid

tests.register("Drag popup: shown while a window is dragged, gone after", 10, () => {
    withPopup(() => {
        const config = dragPopupConfig();
        const { workspaceMock, world } = init(config);
        const [a, b] = workspaceMock.createClientsWithWidths(300, 300);
        let during: DragPopup.Model | null = null;
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(a, new MockQmlPoint(10, 0), () => { during = getDragPopupForTests().model; });
        Assert.assert(during !== null, { message: "the popup shows while dragging" });
        const model = during as unknown as DragPopup.Model;
        Assert.equal(model.sizes.length, 3, { message: "the three default floating sizes" });
        Assert.equal(model.desktops.length, workspaceMock.desktops.length);
        Assert.assert(model.desktops[0].current, { message: "the window's desktop is marked" });
        Assert.assert(model.canTile);
        Assert.equal(getDragPopupForTests().model, null, { message: "hidden after the drop" });
    });
});

tests.register("Drag popup: off shows nothing", 5, () => {
    withPopup(() => {
        const config = dragPopupConfig();
        config.dragPopup = false;
        const { workspaceMock } = init(config);
        const [a, b] = workspaceMock.createClientsWithWidths(300, 300);
        let during: DragPopup.Model | null = null;
        workspaceMock.moveWindow(a, new MockQmlPoint(10, 0), () => { during = getDragPopupForTests().model; });
        Assert.equal(during, null);
    });
});

tests.register("Drag popup: a floating size floats the window at that size, centered", 10, () => {
    withPopup(() => {
        const config = dragPopupConfig();
        const { workspaceMock, world } = init(config);
        const clientManager = getClientManager(world);
        const [a, b] = workspaceMock.createClientsWithWidths(300, 300);
        popupAt(() => "float:1"); // 60%x70%
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(a, toPopup);
        Assert.notTiledClient(clientManager, a);
        const frame = a.getActualFrameGeometry();
        Assert.equal(Math.round(frame.width), Math.round(screen.width * 0.6));
        Assert.equal(Math.round(frame.height), Math.round(screen.height * 0.7));
        Assert.equal(Math.round(frame.x + frame.width / 2), screen.width / 2, { message: "centered across" });
        Assert.equal(Math.round(frame.y + frame.height / 2), screen.height / 2, { message: "centered down" });
    });
});

tests.register("Drag popup: previous tiles before the column in the middle, next after it", 10, () => {
    withPopup(() => {
        const config = dragPopupConfig();
        const { workspaceMock, world } = init(config);
        const clientManager = getClientManager(world);
        const [a, b] = workspaceMock.createClientsWithWidths(300, 300);

        popupAt(() => "prev");
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(b, toPopup);
        Assert.tiledClient(clientManager, b);
        Assert.assert(b.getActualFrameGeometry().x < a.getActualFrameGeometry().x, { message: "b went before a" });

        popupAt(() => "next");
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(b, toPopup);
        Assert.tiledClient(clientManager, b);
        Assert.assert(b.getActualFrameGeometry().x > a.getActualFrameGeometry().x, { message: "b went after a" });
    });
});

tests.register("Drag popup: staying on previous goes on moving the target", 10, () => {
    withPopup(() => {
        const config = dragPopupConfig();
        const { workspaceMock, world } = init(config);
        const clientManager = getClientManager(world);
        const [a, b, c, d] = workspaceMock.createClientsWithWidths(200, 200, 200, 200);
        popupAt(() => "prev");
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(d, toPopup, () => {
            reportMove(d);
            Assert.equal(getDragPopupForTests().hover, "prev", { message: "the popup shows the button under the pointer" });
            for (let i = 0; i < 5; i++) {
                world.do(cm => cm.dragPopupStep());
            }
        });
        Assert.tiledClient(clientManager, d);
        Assert.assert(d.getActualFrameGeometry().x < a.getActualFrameGeometry().x, { message: "d is the first column" });
    });
});

tests.register("Drag popup: a desktop moves the window there, tiled, and shows it", 10, () => {
    withPopup(() => {
        const config = dragPopupConfig();
        const { workspaceMock, world } = init(config);
        const clientManager = getClientManager(world);
        const [a, b] = workspaceMock.createClientsWithWidths(300, 300);
        const target = workspaceMock.desktops[1];
        popupAt(() => "desktop:1");
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(b, toPopup);
        Assert.equal(b.desktops.length, 1);
        Assert.equal(b.desktops[0], target, { message: "b is on the second desktop" });
        Assert.tiledClient(clientManager, b);
        Assert.equal(workspaceMock.currentDesktop, target, { message: "the second desktop is shown" });
    });
});

tests.register("Drag popup: the window's own desktop is no target", 5, () => {
    withPopup(() => {
        const config = dragPopupConfig();
        const { workspaceMock, world } = init(config);
        const clientManager = getClientManager(world);
        const [a, b] = workspaceMock.createClientsWithWidths(300, 300);
        const own = workspaceMock.currentDesktop;
        popupAt(() => "desktop:0");
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(b, toPopup);
        Assert.equal(b.desktops[0], own);
        Assert.tiledClient(clientManager, b, { message: "dropped into the grid as usual" });
    });
});

tests.register("Drag popup: minimize, full screen and close", 5, () => {
    withPopup(() => {
        const config = dragPopupConfig();
        const { workspaceMock, world } = init(config);
        const [a, b, c] = workspaceMock.createClientsWithWidths(200, 200, 200);

        popupAt(() => "minimize");
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(a, toPopup);
        Assert.assert(a.minimized, { message: "minimized" });

        popupAt(() => "fullscreen");
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(b, toPopup);
        Assert.assert(b.fullScreen, { message: "full screen" });

        let closed = false;
        c.closeWindow = () => { closed = true; };
        popupAt(() => "close");
        workspaceMock.cursorPos = new MockQmlPoint(400, 300);
        workspaceMock.moveWindow(c, toPopup);
        Assert.assert(closed, { message: "asked to close" });
    });
});

tests.register("Center on drop: a tiled window that a drag leaves floating goes to the middle", 10, () => {
    const config = dragPopupConfig();
    config.dropToTile = false;
    const { workspaceMock, world } = init(config);
    const clientManager = getClientManager(world);
    const [a, b] = workspaceMock.createClientsWithWidths(300, 300);
    workspaceMock.cursorPos = new MockQmlPoint(400, 300);
    workspaceMock.moveWindow(a, new MockQmlPoint(300, 100), new MockQmlPoint(30, 20));
    Assert.notTiledClient(clientManager, a);
    const frame = a.getActualFrameGeometry();
    Assert.equal(Math.round(frame.x + frame.width / 2), screen.width / 2, { message: "centered across" });
    Assert.equal(Math.round(frame.y + frame.height / 2), screen.height / 2, { message: "centered down" });
});

tests.register("Center on drop: a floating window that is only moved stays where it is dropped", 10, () => {
    const config = dragPopupConfig();
    const { workspaceMock, world } = init(config);
    const clientManager = getClientManager(world);
    const [a, b] = workspaceMock.createClientsWithWidths(300, 300);
    clientManager.floatKwinClient(a);
    const before = a.getActualFrameGeometry().x;
    workspaceMock.cursorPos = new MockQmlPoint(400, 300);
    workspaceMock.moveWindow(a, new MockQmlPoint(-40, 0));
    Assert.notTiledClient(clientManager, a);
    Assert.equal(Math.round(a.getActualFrameGeometry().x), Math.round(before - 40), { message: "moved by the pointer, not centered" });
});

tests.register("Drag popup: floating sizes", 1, () => {
    const sizes = DragPopup.parseSizes("40%x50%, 1200x800, 50 % x 120px, nonsense, 0x10, 150%x20%, 33.3%×66.6%");
    Assert.equal(sizes.length, 4, { message: "the four that read" });
    Assert.equal(JSON.stringify(DragPopup.resolve(sizes[0], { width: 1000, height: 800 })), JSON.stringify({ width: 400, height: 400 }));
    Assert.equal(JSON.stringify(DragPopup.resolve(sizes[1], { width: 1000, height: 600 })), JSON.stringify({ width: 1000, height: 600 }), { message: "never bigger than the work area" });
    Assert.equal(JSON.stringify(DragPopup.centered(400, 300, { x: 100, y: 50, width: 1000, height: 700 })), JSON.stringify({ x: 400, y: 250, width: 400, height: 300 }));
    Assert.equal(DragPopup.desktopOf("desktop:3"), 3);
    Assert.equal(DragPopup.desktopOf("desktop:new"), "new");
    Assert.equal(DragPopup.desktopOf("float:1"), null);
    Assert.equal(DragPopup.floatOf("float:2"), 2);
});

