namespace ClientState {
    // Plasma's own windows: Kabochon never lays out, moves or decorates them
    export class Shell implements State {
        public destroy(passFocus: FocusPassing.Type) {}
    }
}
