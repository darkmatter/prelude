package motd

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"prelude/pkg/ui"
)

const (
	devshellHintBorderBlend = 0.45 // muted warning border against card background
	devshellHintTitleBlend  = 0.80 // calm warning tone for the notice label
)

// DevshellHintView renders the cached-devshell callout shown during
// non-interactive loader (direnv) activation, either replacing the MOTD body
// or appended beneath the card.
type DevshellHintView struct {
	r           renderer
	transparent bool
}

func (v DevshellHintView) Render() string {
	ctx := v.r.blockUI
	fill := v.r.st.blockFill
	if v.transparent {
		ctx = ui.NewContext(v.r.model.Config.Palette, v.r.st.blockBg, true)
		fill = ctx.Fill()
	}

	pal := v.r.model.Config.Palette
	warningC := ctx.Color(pal.Warning)
	borderColor := ctx.BlendBackground(warningC, devshellHintBorderBlend)
	titleColor := ctx.BlendBackground(warningC, devshellHintTitleBlend)

	onSurface := func(c color.Color) lipgloss.Style {
		if ctx.Transparent {
			return lipgloss.NewStyle().Foreground(c)
		}
		return lipgloss.NewStyle().Foreground(c).Background(ctx.Background)
	}

	title := ui.Inline(onSurface(titleColor)).Render("▲ Cached devshell") +
		ui.Inline(ctx.Muted()).Render("  ·  some features aren't active yet")
	action := ui.Inline(ctx.Foreground()).Render("Run ") +
		ui.Inline(ctx.Accent()).Bold(true).Render("nix develop") +
		ui.Inline(ctx.Foreground()).Render(" for the full devshell.")

	var lines []string
	if v.r.contentWidth >= 6 {
		innerWidth := v.r.contentWidth - 2
		pad := 0
		switch {
		case innerWidth >= 16:
			pad = 2
		case innerWidth >= 6:
			pad = 1
		}
		textWidth := max(innerWidth-2*pad, 1)
		lead := fill.Render(strings.Repeat(" ", pad))

		borderStyle := onSurface(borderColor)
		frame := ui.PanelFrame{
			Context:    ctx,
			InnerWidth: innerWidth,
			Border:     &borderStyle,
		}

		lines = append(lines, frame.Top())
		for _, raw := range []string{title, action} {
			for _, wrapped := range ui.WrapText(raw, textWidth) {
				lines = append(lines, frame.Paint(lead+wrapped, fill))
			}
		}
		lines = append(lines, frame.Bottom())
	} else {
		for _, raw := range []string{title, action} {
			lines = append(lines, ui.WrapText(raw, max(v.r.contentWidth, 1))...)
		}
	}

	return ui.PadBlock(
		strings.Join(lines, "\n"),
		v.r.cardWidth,
		v.r.model.Padding.Left,
		v.r.model.Padding.Right,
		fill,
	)
}
