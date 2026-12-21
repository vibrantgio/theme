package tokens

// All values are in dp.

const (
	// MEASURED, save-dialog-{light,dark}.png: the regular push button and
	// pop-up button, both appearances agreeing to the pixel.
	ComfortableControlHeight float32 = 24
	// MEASURED, the small pop-ups in finder-view-options-{light,dark}.png
	// and the Kind pop-up and the − button in
	// finder-search-criteria-{light,dark}.png.
	CompactControlHeight float32 = 20
	// MEASURED, the Save panel's "Tags:" field in
	// save-dialog-{light,dark}.png, edge rows included.
	ComfortableTextFieldHeight float32 = 27
	// MEASURED, the search field in
	// systemsettings-add-input-source-search-{light,dark}.png, edge rows
	// included.
	ComfortableSearchFieldHeight float32 = 26
	// MEASURED, the recess at the top of System Settings' sidebar in
	// system-settings-grouped-box-{light,dark}.png.
	ComfortableSidebarSearchFieldHeight float32 = 28
	// MEASURED, the small text field in
	// finder-search-criteria-{light,dark}.png, edge rows included.
	CompactTextFieldHeight float32 = 21
	// MEASURED, the small search field in
	// automator-search-field-{light,dark}.png, edge rows included.
	CompactSearchFieldHeight float32 = 22
	// MEASURED, systemsettings-sidebar-search-small-{light,dark}.png. The
	// Medium crops give the same rows.
	CompactSidebarSearchFieldHeight float32 = 28
	// MEASURED, Finder's list view in finder-window-light.png: stripes on
	// a 20 px pitch with no seam.
	ComfortableRowHeight float32 = 20
	// MEASURED, Finder's list view at the Small sidebar icon size in
	// finder-list-small-{light,dark}.png. The Medium captures give the
	// same rows.
	CompactRowHeight float32 = 20
	// MEASURED, Reminders' row in reminders-row-selected-{light,dark}.png,
	// read in "What a control inside a row measures" in
	// organisation/reference/macos/controls.md. No capture holds this kind
	// of row at the platform's small setting, so Compact uses the same
	// value.
	ContentListRowHeight float32 = 32
	// MEASURED, the pitch between the two "Options:" checkboxes in
	// save-dialog-{light,dark}.png.
	ComfortableCheckboxRowHeight float32 = 22
	// MEASURED, the pitch between the Show item info and Show icon preview
	// checkboxes in finder-view-options-{light,dark}.png.
	CompactCheckboxRowHeight float32 = 20
	// MEASURED, every bordered control in finder-window-untinted-dark.png,
	// finder-window-untinted-light.png, finder-window-light.png and
	// finder-window.png. mail-window.png and notes-toolbar.png agree, so
	// the number is the platform's and not one application's.
	ComfortableToolbarControlHeight float32 = 36
	// CARRIED: no stored capture holds a toolbar drawn at the platform's
	// small size, so this carries the measured 36.
	CompactToolbarControlHeight float32 = 36
	// Exported so that a reader sees the chip and control heights as one
	// number apart, not two picks.
	ChipDrop float32 = 4
)

// All values are in dp.
//
// Typography does not move with density. A control's pointer target is the box
// it draws, with nothing added around it, so two controls side by side never
// claim the same pixels.
type Density struct {
	// A floor: a control draws max(ControlHeight, line) and centres the
	// line in it. A control never adds padding to the line to make its
	// height.
	//
	// A field uses its own field height instead: on this platform a field
	// is taller than a button.
	ControlHeight float32
	// A floor, as ControlHeight is. A text field uses it wherever it
	// stands outside a toolbar.
	TextFieldHeight float32
	// The search field's form variant uses it.
	SearchFieldHeight float32
	// The search field's chrome variant uses it in a sidebar.
	SidebarSearchFieldHeight float32
	// A pin, not a floor: rows tile, and a row that grew with its content
	// would cost the virtualised list the constant-time look-ahead that
	// lets it lay out only what is on screen. A sidebar's row is
	// patterns/sidebar's own number, not this one.
	//
	// A change here re-pitches every dense list and table in the system.
	RowHeight float32
	// A pin, as RowHeight is. The platform draws the content list row 32
	// px tall against the table row's 20.
	ContentListRowHeight float32
	// The footprint the checkbox's and the radio's 16 dp symbol is centred
	// in, and the pointer target of both. A pin: the symbol does not grow,
	// so there is no content box to clear.
	CheckboxRowHeight float32
	// A floor for a bordered control in a toolbar band, a search field
	// included: the platform draws 36 px there against the dialog pop-up's
	// 24. In a sidebar the search field uses SidebarSearchFieldHeight.
	ToolbarControlHeight float32
	// MEASURED, the title inset from the fill to the first covered column:
	// 13 for the regular push button and pop-up in
	// save-panel-footer-untinted-{light,dark}.png and
	// save-panel-untinted-{light,dark}.png, 11 for the small pop-up in
	// finder-view-options-{light,dark}.png and
	// finder-search-criteria-{light,dark}.png.
	//
	// The small push button centres its title in a width it sets itself,
	// so the small pop-up gives the Compact inset.
	PaddingX float32
	// CARRIED: the platform draws no chip, so the control's measured inset
	// does not apply and no capture measures it.
	ChipPaddingX float32
	// CARRIED: no capture measures a symbol in a control yet. No padding
	// derives it.
	SymbolSize float32
}

// A method rather than a field, so that no Density value can carry a chip
// height that has come loose from its control height.
//
// The chip's pointer target is the chip.
func (d Density) ChipHeight() float32 { return d.ControlHeight - ChipDrop }

// Treat these as read-only: a change to a package-level value changes it for
// every consumer in the process. Copy and edit a value instead.
var (
	Comfortable = Density{ControlHeight: ComfortableControlHeight, TextFieldHeight: ComfortableTextFieldHeight, SearchFieldHeight: ComfortableSearchFieldHeight, SidebarSearchFieldHeight: ComfortableSidebarSearchFieldHeight, RowHeight: ComfortableRowHeight, ContentListRowHeight: ContentListRowHeight, CheckboxRowHeight: ComfortableCheckboxRowHeight, ToolbarControlHeight: ComfortableToolbarControlHeight, PaddingX: 13, ChipPaddingX: 8, SymbolSize: 20}
	Compact     = Density{ControlHeight: CompactControlHeight, TextFieldHeight: CompactTextFieldHeight, SearchFieldHeight: CompactSearchFieldHeight, SidebarSearchFieldHeight: CompactSidebarSearchFieldHeight, RowHeight: CompactRowHeight, ContentListRowHeight: ContentListRowHeight, CheckboxRowHeight: CompactCheckboxRowHeight, ToolbarControlHeight: CompactToolbarControlHeight, PaddingX: 11, ChipPaddingX: 11, SymbolSize: 19}
)
