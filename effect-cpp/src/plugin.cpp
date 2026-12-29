#include "KwinVersion.h"
#include "DecorationsEffect.h"

namespace KabochonDecorations
{
KWIN_EFFECT_FACTORY_SUPPORTED(Effect, "metadata.json", return kabochonKwinMatches() && Effect::supported();)
}

#include "plugin.moc"
