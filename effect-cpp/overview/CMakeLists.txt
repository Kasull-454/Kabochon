find_package(Qt6 REQUIRED COMPONENTS Quick Qml)
# the overview's own toggle, for when it runs without the script
find_package(KF6 REQUIRED COMPONENTS GlobalAccel)

kcoreaddons_add_plugin(kabochon_overview
    SOURCES OverviewEffect.h OverviewEffect.cpp main.cpp
    INSTALL_NAMESPACE "kwin/effects/plugins")

qt_add_resources(kabochon_overview kabochon_overview_qml
    PREFIX "/kabochon/overview"
    FILES qml/Main.qml qml/SearchResults.qml qml/tile.frag.qsb qml/kawase_down.frag.qsb qml/kawase_up.frag.qsb qml/pad.frag.qsb qml/shadow.frag.qsb qml/desk.frag.qsb)

target_include_directories(kabochon_overview PRIVATE ${CMAKE_CURRENT_SOURCE_DIR}/../common)
target_link_libraries(kabochon_overview PRIVATE
    KWin::kwin
    ${KABOCHON_MODIFIER_ONLY_LIBS}
    KF6::ConfigCore
    KF6::ConfigGui
    KF6::CoreAddons
    KF6::GlobalAccel
    Qt6::Gui
    Qt6::DBus
    Qt6::Quick
    Qt6::Qml)
