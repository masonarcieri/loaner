#pragma once
#define NOMINMAX
#include <algorithm>
#include <atomic>
#include <cassert>
#include <chrono>
#include <cmath>
#include <cstddef>
#include <cstdint>
#include <cstdio>
#include <cstring>
#include <ctime>
#include <functional>
#include <memory>
#include <mutex>
#include <string>
#include <thread>
#include <utility>
#include <tuple>
#include <vector>
#include <map>
#include <sal.h>
using std::min;
using std::max;
#define WIDTHBYTES(bits) ((DWORD)(((bits)+31) & (~31)) / 8)
#define DIBWIDTHBYTES(bi) (DWORD)WIDTHBYTES((DWORD)(bi).biWidth * (DWORD)(bi).biBitCount)
#define _DIBSIZE(bi) (DIBWIDTHBYTES(bi) * (DWORD)(bi).biHeight)
#define DIBSIZE(bi) ((bi).biHeight < 0 ? (-1)*(_DIBSIZE(bi)) : _DIBSIZE(bi))
#define BIT_MASKS_MATCH(pbmi1,pbmi2) (((pbmi1)->dwBitMasks[iRED] == (pbmi2)->dwBitMasks[iRED]) && ((pbmi1)->dwBitMasks[iGREEN] == (pbmi2)->dwBitMasks[iGREEN]) && ((pbmi1)->dwBitMasks[iBLUE] == (pbmi2)->dwBitMasks[iBLUE]))
#define PALETTISED(pbmi) ((pbmi)->bmiHeader.biBitCount <= iPALETTE)
#define PALETTE_ENTRIES(pbmi) ((DWORD) 1 << (pbmi)->bmiHeader.biBitCount)
#define TRUECOLOR(pbmi) ((TRUECOLORINFO *)(((LPBYTE)&((pbmi)->bmiHeader)) + (pbmi)->bmiHeader.biSize))
#define COLORS(pbmi) ((RGBQUAD *)(((LPBYTE)&((pbmi)->bmiHeader)) + (pbmi)->bmiHeader.biSize))
#define BITMASKS(pbmi) ((DWORD *)(((LPBYTE)&((pbmi)->bmiHeader)) + (pbmi)->bmiHeader.biSize))
#define SIZE_EGA_PALETTE (iEGA_COLORS * sizeof(RGBQUAD))
#define SIZE_PALETTE (iPALETTE_COLORS * sizeof(RGBQUAD))
#define SIZE_MASKS (iMASK_COLORS * sizeof(DWORD))
#define SIZE_PREHEADER (FIELD_OFFSET(VIDEOINFOHEADER,bmiHeader))
#define SIZE_VIDEOHEADER (sizeof(BITMAPINFOHEADER) + SIZE_PREHEADER)
#define HEADER(pVideoInfo) (&(((VIDEOINFOHEADER *) (pVideoInfo))->bmiHeader))
#undef __control_entrypoint
#define __control_entrypoint(...)
#undef __deref_in
#define __deref_in
#undef __deref_inout_opt
#define __deref_inout_opt
#undef __deref_out
#define __deref_out
#undef __deref_out_opt
#define __deref_out_opt
#undef __deref_out_range
#define __deref_out_range(...)
#undef __field_ecount_opt
#define __field_ecount_opt(...)
#undef __format_string
#define __format_string
#undef __in
#define __in
#undef __in_bcount
#define __in_bcount(...)
#undef __in_bcount_opt
#define __in_bcount_opt(...)
#undef __in_ecount
#define __in_ecount(...)
#undef __in_opt
#define __in_opt
#undef __inout
#define __inout
#undef __inout_ecount_full
#define __inout_ecount_full(...)
#undef __inout_opt
#define __inout_opt
#undef __out
#define __out
#undef __out_bcount
#define __out_bcount(...)
#undef __out_ecount
#define __out_ecount(...)
#undef __out_ecount_part
#define __out_ecount_part(...)
#undef __out_opt
#define __out_opt
#undef __out_range
#define __out_range(...)
#undef __success
#define __success(...)
