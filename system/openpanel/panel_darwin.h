#ifndef VGIO_THEME_SYSTEM_OPENPANEL_PANEL_DARWIN_H
#define VGIO_THEME_SYSTEM_OPENPANEL_PANEL_DARWIN_H

#include <stdint.h>

// dir is the directory the panel opens at; an empty or NULL dir leaves the
// start directory to the platform. The answer arrives through
// vgioOpenPanelChosen with handle and the chosen path, or with NULL where the
// reader cancelled. Where view is zero, or its
// window has gone, the panel is standalone: a chooser the reader can answer is
// better than none. It returns at once. The panel is put up on the main queue,
// the only thread AppKit may present from, so the caller must not wait for the
// calling thread to finish the work.
extern void vgio_openpanel_directory(uintptr_t view, const char *dir, uintptr_t handle);

#endif
