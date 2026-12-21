#ifndef VGIO_THEME_SYSTEM_NSCOLORS_DARWIN_H
#define VGIO_THEME_SYSTEM_NSCOLORS_DARWIN_H

// dark == 0 selects aqua and any other value darkAqua. rgba receives four
// non-premultiplied sRGB bytes. It returns 0 when NSColor has no property of
// that name (an older system than the name) or the colour cannot be converted
// to sRGB; on 0 nothing is written, and the caller keeps its recorded value. The
// drawing appearance is thread-local and set for the duration of the call, so
// any thread may call it, with no window and no NSApplication.
extern int vgio_theme_nscolor(const char *name, int dark, unsigned char *rgba);

#endif
