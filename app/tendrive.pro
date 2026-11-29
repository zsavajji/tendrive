# Tendrive's UI is a shared object, the bar's Qnx/Cascades entry point, which the launcher's /bin/cascades (already
# holding Cascades and Qt) loads and whose exported main() it calls (base-bb10 docs/14-cascades-launcher.md). Built by
# scripts/build-app.sh, out of tree in build/app-ui.
TEMPLATE = lib
TARGET = tendrive
CONFIG += qt warn_on release plugin
QT += declarative network gui
LIBS += -lbbcascades -lbbdata -lbbsystem -lbb -lbps
QMAKE_CXXFLAGS += -Wno-psabi
# gcc 4.8.3 and C++11 on Dinkumware's headers, linked against 4.6.3's Dinkumware library: the one standard library Qt and
# Cascades load (AGENT_CONTEXT.md section 4). gnu++11, not c++11: strict ISO hides POSIX calls.
QMAKE_CC = qcc -V4.8.3,gcc_ntoarmv7le
QMAKE_CXX = qcc -V4.8.3,gcc_ntoarmv7le_cpp
QMAKE_LINK = $$QMAKE_CXX
QMAKE_LINK_SHLIB = $$QMAKE_CXX
QMAKE_LINK_C = $$QMAKE_CC
QMAKE_LINK_C_SHLIB = $$QMAKE_CC
QMAKE_CXXFLAGS += -std=gnu++11
LIBS += -L$$(QNX_TARGET)/armle-v7/lib/gcc/4.6.3 -lcpp
# Every CPU has NEON and QNX has no runtime detection; the plain -fstack-protector stays (AGENT_CONTEXT.md section 6).
QMAKE_CFLAGS += -mfpu=neon
QMAKE_CXXFLAGS += -mfpu=neon
QMAKE_CFLAGS -= -fstack-protector-all
QMAKE_CXXFLAGS -= -fstack-protector-all

SOURCES += src/main.cpp src/EngineLink.cpp src/Source.cpp src/Share.cpp src/MemoryPatch.cpp
HEADERS += src/EngineLink.h src/Source.h src/Share.h src/MemoryPatch.h

DESTDIR = app
OBJECTS_DIR = obj
MOC_DIR = moc

# As a shared object loaded into a process that already holds the system's libraries, our own globals would otherwise
# bind to a same-named symbol loaded before us.
QMAKE_LFLAGS += -Wl,-Bsymbolic

CODECFORTR = UTF-8
CODECFORSRC = UTF-8
