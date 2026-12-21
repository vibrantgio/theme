#ifndef VGIO_THEME_SYSTEM_NAMING_NAMING_DARWIN_H
#define VGIO_THEME_SYSTEM_NAMING_NAMING_DARWIN_H

// It returns -1, 0 or 1, by NSString's localizedStandardCompare:, the comparison
// the platform's file browser sorts by. Both arguments are UTF-8. A byte
// sequence that is not UTF-8 is compared as the empty name rather than refused,
// so a listing with one unreadable name still sorts. The comparison touches no
// application state, so it needs no window and no NSApplication, and any thread
// may call it.
extern int vgio_naming_compare(const char *a, const char *b);

#endif
