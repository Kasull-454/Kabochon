// `savedState` is what the previous run of the script saved (see Kabochon.saveState); empty on a first start
function init(savedState = "") {
    const config = loadConfig();
    return new Kabochon(config, new World(config, null, Kabochon.parseState(savedState)));
}
