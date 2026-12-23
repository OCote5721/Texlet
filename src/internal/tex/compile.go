package tex

import (
	"context"
	"errors"
	"math"
)

// Compiler accepts trusted, explicitly submitted drafts only. Executable paths
// are local preferences and never part of the source or exported metadata.
type Compiler struct {
	XeLaTeX         XeLaTeX
	GhostscriptPath string
}

// Artifact holds the same immutable input snapshot used to produce the PDF.
// Width, height and optional baseline offset refer to the final page, in bp.
type Artifact struct {
	Source            Source
	Auto              bool // The editor requested Auto. Source.Mode is the applied mode.
	SizePT            float64
	PDF               []byte
	WidthBP, HeightBP float64
	BaselineBP        *float64
}

func (c Compiler) Compile(ctx context.Context, s Source, sizePT float64) (Artifact, string, error) {
	if err := ctx.Err(); err != nil {
		return Artifact{}, "", err
	}
	if math.IsNaN(sizePT) || sizePT < 1 || sizePT > 512 {
		return Artifact{}, "", errors.New("字号应在 1 到 512 pt 之间")
	}
	gs, err := FindGhostscript(c.GhostscriptPath)
	if err != nil {
		return Artifact{}, "", err
	}
	page, log, err := c.XeLaTeX.Typeset(ctx, s)
	if err != nil {
		return Artifact{}, log, err
	}
	box, gsLog, err := measureInk(ctx, gs, page.PDF)
	log += "\n[Ghostscript]\n" + gsLog
	if err != nil {
		return Artifact{}, log, err
	}
	result, err := crop(ctx, page, box, sizePT)
	if err != nil {
		return Artifact{}, log, err
	}
	result.Source = s
	result.SizePT = sizePT
	return result, log, nil
}
