#!/bin/sh
set -e
cd "$(dirname "$0")"
CXX=${CXX:-x86_64-w64-mingw32-g++}
SRC=softcam/src
OUT=$(mktemp -d)
FLAGS="-O2 -std=c++17 -DUNICODE -D_UNICODE -DNDEBUG -DWIN32 -D_WINDOWS -DAM_NOVTABLE= -I$SRC -Icompat -I$SRC/baseclasses -I$SRC/softcamcore -include compat/salcompat.h -fpermissive -w"
for f in $SRC/baseclasses/*.cpp $SRC/softcamcore/*.cpp $SRC/softcam/softcam.cpp compat/cookie.cpp; do
  case "$f" in *winutil.cpp) continue ;; esac
  $CXX $FLAGS -c "$f" -o "$OUT/$(echo "$f" | tr / _).o"
done
$CXX -shared -s -o loanercam.dll "$OUT"/*.o $SRC/softcam/softcam.def -static -static-libgcc -static-libstdc++ \
  -lstrmiids -lole32 -loleaut32 -luuid -lwinmm -luser32 -lgdi32 -ladvapi32 -lquartz
rm -rf "$OUT"
echo built loanercam.dll
