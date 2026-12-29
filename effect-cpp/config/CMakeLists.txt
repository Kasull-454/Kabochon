# Kabochon's settings page for System Settings (Window Management > KWin Scripts > Kabochon > Configure).
# It shows the same config.ui and main.xml as KWin's generic script page, plus reset buttons.
find_package(Qt6 QUIET COMPONENTS UiTools DBus)
# one find_package per module: a missing component of the already required KF6 package would
# make feature_summary() in the parent abort the whole build
foreach(_kabochon_mod KCMUtils ConfigWidgets GlobalAccel XmlGui I18n)
    find_package(KF6${_kabochon_mod} QUIET)
endforeach()

if(NOT Qt6UiTools_FOUND OR NOT Qt6DBus_FOUND OR NOT KF6KCMUtils_FOUND OR NOT KF6ConfigWidgets_FOUND OR NOT KF6GlobalAccel_FOUND OR NOT KF6XmlGui_FOUND OR NOT KF6I18n_FOUND)
    message(WARNING "Qt6 UiTools or KF6 KCMUtils, ConfigWidgets, GlobalAccel, XmlGui or I18n (kf6-kglobalaccel-devel, kf6-kxmlgui-devel, kf6-ki18n-devel) not found: skipping Kabochon's settings page (KWin's generic one is used)")
    return()
endif()

set(CMAKE_AUTOMOC ON)
# the texts are looked up in the catalog "kabochon" (po/, installed by install.sh)
add_definitions(-DTRANSLATION_DOMAIN="kabochon")
add_library(kcm_kabochon MODULE KabochonConfig.cpp)
target_link_libraries(kcm_kabochon PRIVATE
    KF6::KCMUtils
    KF6::ConfigCore
    KF6::ConfigGui
    KF6::ConfigWidgets
    KF6::GlobalAccel
    KF6::CoreAddons
    KF6::XmlGui
    KF6::I18n
    Qt6::Widgets
    Qt6::UiTools
    Qt6::DBus)
target_include_directories(kcm_kabochon PRIVATE ${CMAKE_CURRENT_SOURCE_DIR}/../common)
set_target_properties(kcm_kabochon PROPERTIES PREFIX "")
install(TARGETS kcm_kabochon DESTINATION ${KDE_INSTALL_QTPLUGINDIR}/kwin/effects/configs)
