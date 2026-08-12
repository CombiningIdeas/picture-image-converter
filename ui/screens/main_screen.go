package screens

import (
	"image/color"
	"picture_image_converter/internal/core"
	"picture_image_converter/internal/utils/errors"
	"picture_image_converter/ui/localization"
	"picture_image_converter/ui/presenters"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// MainScreen manages the main application window UI
type MainScreen struct {
	window    fyne.Window               // main application window
	presenter *presenters.MainPresenter // presenter handling business logic

	fileEntry       *widget.Entry  // file path input field
	fileBtn         *widget.Button // button to open file picker
	sizeEntry       *widget.Entry  // target file size in MB
	minQEntry       *widget.Entry  // minimum JPEG quality (0-100)
	stepEntry       *widget.Entry  // quality search step
	widthEntry      *widget.Entry  // max width in pixels (0 = no limit)
	heightEntry     *widget.Entry  // max height in pixels (0 = no limit)
	formatSelect    *widget.Select // output format selection (jpeg/png)
	resultLabel     *widget.Label  // shows output file path
	qualityLabel    *widget.Label  // shows used quality value
	sizeResultLabel *widget.Label  // shows resulting file size
	langSelect      *widget.Select // language selection dropdown

	selectedPath string // currently selected input file path
}

// NewMainScreen creates a new main screen instance
func NewMainScreen(w fyne.Window, presenter *presenters.MainPresenter) *MainScreen {
	return &MainScreen{window: w, presenter: presenter}
}

// Build constructs the main UI layout and returns it
func (s *MainScreen) Build() fyne.CanvasObject {
	// Save current field values before rebuilding (preserve state across language changes)
	var oldSize, oldMinQ, oldStep, oldWidth, oldHeight, oldFormat, oldSelectedPath, oldResult, oldQuality, oldSizeResult string

	if s.sizeEntry != nil {
		oldSize = s.sizeEntry.Text
	}
	if s.minQEntry != nil {
		oldMinQ = s.minQEntry.Text
	}
	if s.stepEntry != nil {
		oldStep = s.stepEntry.Text
	}
	if s.widthEntry != nil {
		oldWidth = s.widthEntry.Text
	}
	if s.heightEntry != nil {
		oldHeight = s.heightEntry.Text
	}
	if s.formatSelect != nil {
		oldFormat = s.formatSelect.Selected
	}
	if s.fileEntry != nil {
		oldSelectedPath = s.fileEntry.Text
	} else {
		oldSelectedPath = s.selectedPath
	}
	if s.resultLabel != nil {
		oldResult = s.resultLabel.Text
	}
	if s.qualityLabel != nil {
		oldQuality = s.qualityLabel.Text
	}
	if s.sizeResultLabel != nil {
		oldSizeResult = s.sizeResultLabel.Text
	}

	// Also preserve the selected path separately (it's not tied to a widget)
	if s.selectedPath != "" {
		oldSelectedPath = s.selectedPath
	}

	title := widget.NewLabelWithStyle(
		localization.Global.T("window_title"),
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)

	// File selection widgets
	s.fileEntry = widget.NewEntry()
	s.fileEntry.SetPlaceHolder(localization.Global.T("choose_file"))
	s.fileEntry.Disable()
	s.fileBtn = widget.NewButtonWithIcon(
		localization.Global.T("select_image"),
		theme.FileIcon(),
		s.selectFile,
	)

	// Input fields – restore old values if available, else defaults
	s.sizeEntry = widget.NewEntry()
	if oldSize != "" {
		s.sizeEntry.SetText(oldSize)
	} else {
		s.sizeEntry.SetText("5.0")
	}

	s.minQEntry = widget.NewEntry()
	if oldMinQ != "" {
		s.minQEntry.SetText(oldMinQ)
	} else {
		s.minQEntry.SetText("50")
	}

	s.stepEntry = widget.NewEntry()
	if oldStep != "" {
		s.stepEntry.SetText(oldStep)
	} else {
		s.stepEntry.SetText("2")
	}

	s.widthEntry = widget.NewEntry()
	if oldWidth != "" {
		s.widthEntry.SetText(oldWidth)
	} else {
		s.widthEntry.SetText("0")
	}

	s.heightEntry = widget.NewEntry()
	if oldHeight != "" {
		s.heightEntry.SetText(oldHeight)
	} else {
		s.heightEntry.SetText("0")
	}

	s.formatSelect = widget.NewSelect([]string{"jpeg", "png"}, func(selected string) {
		s.updateFieldsVisibility()
	})

	if oldFormat != "" {
		s.formatSelect.SetSelected(oldFormat)
	} else {
		s.formatSelect.SetSelected("jpeg")
	}

	// Language selection
	langs := []string{"en", "ru", "fr", "es", "zh", "ar"}
	langNames := []string{
		localization.Global.T("language_en"),
		localization.Global.T("language_ru"),
		localization.Global.T("language_fr"),
		localization.Global.T("language_es"),
		localization.Global.T("language_zh"),
		localization.Global.T("language_ar"),
	}

	s.langSelect = widget.NewSelect(langNames, func(selected string) {
		var code string
		for i, name := range langNames {
			if name == selected {
				code = langs[i]
				break
			}
		}
		if code != "" && code != localization.Global.GetLanguage() {
			localization.Global.SetLanguage(code)
			_ = s.presenter.SaveLanguage(code)
			// Rebuild UI with new language, preserving state
			newContent := s.Build()
			s.window.SetContent(newContent)
			s.window.Canvas().Refresh(newContent)
		}
	})

	cur := s.presenter.GetCurrentLanguage()
	for i, code := range langs {
		if code == cur {
			s.langSelect.SetSelected(langNames[i])
			break
		}
	}

	s.updateFieldsVisibility()

	// Main form with conversion parameters
	form := widget.NewForm(
		widget.NewFormItem(localization.Global.T("target_size_mb"), s.sizeEntry),
		widget.NewFormItem(localization.Global.T("min_quality"), s.minQEntry),
		widget.NewFormItem(localization.Global.T("step"), s.stepEntry),
		widget.NewFormItem(localization.Global.T("max_width"), s.widthEntry),
		widget.NewFormItem(localization.Global.T("max_height"), s.heightEntry),
		widget.NewFormItem(localization.Global.T("output_format"), s.formatSelect),
		widget.NewFormItem(localization.Global.T("select_language"), s.langSelect),
	)

	// Result display labels
	s.resultLabel = widget.NewLabel("")
	s.qualityLabel = widget.NewLabel("")
	s.sizeResultLabel = widget.NewLabel("")
	if oldResult != "" {
		s.resultLabel.SetText(oldResult)
	}
	if oldQuality != "" {
		s.qualityLabel.SetText(oldQuality)
	}
	if oldSizeResult != "" {
		s.sizeResultLabel.SetText(oldSizeResult)
	}

	resultBox := container.NewVBox(
		widget.NewLabelWithStyle(localization.Global.T("result_path"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		s.resultLabel,
		widget.NewLabelWithStyle(localization.Global.T("result_quality"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		s.qualityLabel,
		widget.NewLabelWithStyle(localization.Global.T("result_size"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		s.sizeResultLabel,
	)

	resultBox = container.NewPadded(resultBox)

	// Action buttons
	btnSelect := widget.NewButtonWithIcon(localization.Global.T("select_image"), theme.FileIcon(), s.selectFile)
	btnSelect.Importance = widget.MediumImportance

	btnConvert := widget.NewButtonWithIcon(localization.Global.T("convert"), theme.ConfirmIcon(), s.convert)
	btnConvert.Importance = widget.HighImportance

	btnHelp := widget.NewButtonWithIcon("", theme.HelpIcon(), s.showAboutDialog)
	btnHelp.Importance = widget.LowImportance

	buttons := container.NewHBox(btnSelect, btnConvert, btnHelp)

	rightColumn := container.NewVBox(resultBox, buttons)

	columns := container.NewHBox(
		container.NewPadded(form),
		container.NewPadded(rightColumn),
	)

	// Footer
	footer := canvas.NewText(
		localization.Global.T("footer_copyright"),
		color.Gray{0x80},
	)

	footer.TextSize = 12
	footer.Alignment = fyne.TextAlignCenter

	mainVBox := container.NewVBox(
		container.NewCenter(title),
		widget.NewSeparator(),
		columns,
		widget.NewSeparator(),
		container.NewCenter(footer),
	)

	// Restore selected file path if any
	if oldSelectedPath != "" {
		s.selectedPath = oldSelectedPath
		s.fileEntry.SetText(oldSelectedPath)
	}

	return container.NewPadded(mainVBox)
}

// showAboutDialog displays the "About" window with application information
func (s *MainScreen) showAboutDialog() {
	title := localization.Global.T("info")
	text := localization.Global.T("info_text")

	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	label.Alignment = fyne.TextAlignLeading
	label.Selectable = true

	scroll := container.NewScroll(label)

	// Dialog size adapts to window size (80% width, 80% height)
	winSize := s.window.Canvas().Size()
	width := winSize.Width * 0.8
	height := winSize.Height * 0.8

	d := dialog.NewCustom(
		title,
		localization.Global.T("close"),
		scroll,
		s.window,
	)

	d.Resize(fyne.NewSize(width, height))
	d.Show()
}

// updateFieldsVisibility enables/disables JPEG-specific fields based on selected format
func (s *MainScreen) updateFieldsVisibility() {
	isJPEG := s.formatSelect.Selected == "jpeg"
	if isJPEG {
		s.sizeEntry.Enable()
		s.minQEntry.Enable()
		s.stepEntry.Enable()
	} else {
		s.sizeEntry.Disable()
		s.minQEntry.Disable()
		s.stepEntry.Disable()
	}
}

// selectFile opens a file picker dialog and stores the selected path
func (s *MainScreen) selectFile() {
	dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil || reader == nil {
			return
		}
		defer reader.Close()
		s.selectedPath = reader.URI().Path()
		s.fileEntry.SetText(s.selectedPath)
	}, s.window)
}

// newLoadingDialog creates a modal popup with an infinite progress bar
// The popup has no close button and cannot be dismissed by clicking outside
func newLoadingDialog(window fyne.Window) (*widget.ProgressBarInfinite, *widget.PopUp) {
	progress := widget.NewProgressBarInfinite()
	progress.Start()

	content := container.NewVBox(
		widget.NewLabel(localization.Global.T("processing")),
		progress,
	)

	// Triple padding gives a noticeably larger background
	paddedContent := container.NewPadded(
		container.NewPadded(
			container.NewPadded(content),
		),
	)

	// Create a modal popup – blocks interaction with the main window and cannot be closed by the user
	popup := widget.NewModalPopUp(paddedContent, window.Canvas())

	return progress, popup
}

// convert reads the current settings, runs the conversion, and displays the result
func (s *MainScreen) convert() {
	if s.selectedPath == "" {
		dialog.ShowInformation(
			localization.Global.T("error"),
			localization.Global.T("error_select_image"),
			s.window,
		)
		return
	}

	// Parse target size
	targetMB, err := strconv.ParseFloat(s.sizeEntry.Text, 64)
	if err != nil || targetMB < 0 {
		dialog.ShowInformation(
			localization.Global.T("error"),
			localization.Global.T("error_target_size"),
			s.window,
		)
		return
	}
	targetSize := int64(targetMB * 1024 * 1024)

	// Parse quality
	minQ, err := strconv.Atoi(s.minQEntry.Text)
	if err != nil || minQ < 0 || minQ > 100 {
		dialog.ShowInformation(
			localization.Global.T("error"),
			localization.Global.T("error_min_quality"),
			s.window,
		)
		return
	}

	// Parse step
	step, err := strconv.Atoi(s.stepEntry.Text)
	if err != nil || step < 0 || step > 100 {
		dialog.ShowInformation(
			localization.Global.T("error"),
			localization.Global.T("error_step_invalid"),
			s.window,
		)
		return
	}

	// Parse max width
	maxW, err := strconv.Atoi(s.widthEntry.Text)
	if err != nil || maxW < 0 {
		dialog.ShowInformation(
			localization.Global.T("error"),
			localization.Global.T("error_width_invalid"),
			s.window,
		)
		return
	}

	// Parse max height
	maxH, err := strconv.Atoi(s.heightEntry.Text)
	if err != nil || maxH < 0 {
		dialog.ShowInformation(
			localization.Global.T("error"),
			localization.Global.T("error_height_invalid"),
			s.window,
		)
		return
	}

	format := s.formatSelect.Selected

	opts := core.ConvertOptions{
		TargetSize:   targetSize,
		MinQuality:   minQ,
		Step:         step,
		MaxWidth:     maxW,
		MaxHeight:    maxH,
		OutputFormat: format,
	}

	// Show loading popup (modal, no close button)
	progress, loadingPopup := newLoadingDialog(s.window)
	loadingPopup.Show()

	// Run conversion in a goroutine so UI stays responsive
	go func() {
		result, err := s.presenter.ConvertImage(s.selectedPath, opts)

		// Update UI on the main thread
		fyne.Do(func() {
			progress.Stop()
			loadingPopup.Hide()

			if err != nil {
				switch err {
				case errors.ErrInvalidFormat:
					dialog.ShowInformation(
						localization.Global.T("error"),
						localization.Global.T("invalid_format"),
						s.window,
					)
				case errors.ErrFileTooLarge:
					dialog.ShowInformation(
						localization.Global.T("error"),
						localization.Global.T("file_too_large"),
						s.window,
					)
				case errors.ErrReadFile:
					dialog.ShowInformation(
						localization.Global.T("error"),
						localization.Global.T("error_read_file"),
						s.window,
					)
				case errors.ErrWriteFile:
					dialog.ShowInformation(
						localization.Global.T("error"),
						localization.Global.T("error_write_file"),
						s.window,
					)
				default:
					dialog.ShowError(err, s.window)
				}
				return
			}

			// Display results
			s.resultLabel.SetText(result.OutputPath)
			s.qualityLabel.SetText(strconv.Itoa(result.Quality) + "%")
			s.sizeResultLabel.SetText(strconv.FormatFloat(float64(result.FinalSize)/(1024*1024), 'f', 2, 64) + " MB")

			dialog.ShowInformation(
				localization.Global.T("success"),
				localization.Global.T("success_conversion"),
				s.window,
			)
		})
	}()
}
