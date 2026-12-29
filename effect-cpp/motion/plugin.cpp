#include "KwinVersion.h"
#include "MotionEffect.h"

namespace KabochonMotion
{
KWIN_EFFECT_FACTORY_SUPPORTED(Effect, "metadata.json", return kabochonKwinMatches() && Effect::supported();)
}

#include "plugin.moc"
