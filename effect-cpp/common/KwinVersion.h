// The effects read private KWin fields through header offsets, so one built for another KWin than the running one can
// corrupt memory (a KWin package update installs new effects while the old KWin still runs, issue 153). Every plugin's
// supported() asks kabochonKwinMatches(): KWin then refuses to create the effect (loadEffect returns false).
// KABOCHON_KWIN_BUILT is the KWin_VERSION cmake found at build time (KWin's PROJECT_VERSION), the running KWin sets the same as its
// application version (kwin_wayland --version). Strict: bugfix releases can move the offsets too.
#pragma once
#include <QCoreApplication>
#include <QDebug>
#include <QString>

inline bool kabochonVersionMatches(const QString &running, const QString &built)
{
    // an unknown running version (not set) cannot be checked: do not disable Kabochon for it
    return running.trimmed().isEmpty() || running.trimmed() == built.trimmed();
}

#ifndef KABOCHON_KWIN_BUILT
#define KABOCHON_KWIN_BUILT ""
#endif

inline bool kabochonKwinMatches()
{
    static const bool ok = [] {
        const QString running = QCoreApplication::applicationVersion();
        const QString built = QStringLiteral(KABOCHON_KWIN_BUILT);
        const bool match = kabochonVersionMatches(running, built);
        if (!match) {
            qWarning("kabochon: effect built for KWin %s, KWin %s is running: not loading it (log out and in)",
                     qPrintable(built), qPrintable(running));
        }
        return match;
    }();
    return ok;
}
