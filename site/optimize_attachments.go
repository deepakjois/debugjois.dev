package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"os/exec"

	"golang.org/x/image/draw"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
)

// maxAttachmentWidth is the widest an attachment needs to be. The site shows
// images at most about 420 CSS pixels wide, so 1200 pixels covers screens of
// up to about 3x pixel density.
const maxAttachmentWidth = 1200

// optimizedProperty is the Drive app property that marks an attachment as
// already optimized, so later runs skip it.
const optimizedProperty = "debugjois-optimized"

type OptimizeAttachmentsCmd struct {
	SharedDriveName string `env:"OBSIDIAN_SHARED_DRIVE" default:"obsidian" help:"Name of the Google Drive shared drive"`
	VaultFolder     string `env:"OBSIDIAN_VAULT_FOLDER" default:"PersonalKnowledgeWiki" help:"Name of the vault folder within the shared drive"`
	DryRun          bool   `help:"Report savings without changing files in Drive" name:"dryrun"`
}

// Run shrinks PNG attachments in Drive in place, keeping their names and IDs:
// it caps their width at maxAttachmentWidth and quantizes them with pngquant.
func (o *OptimizeAttachmentsCmd) Run() error {
	if _, err := exec.LookPath("pngquant"); err != nil {
		return fmt.Errorf("pngquant is required: %w", err)
	}

	srv, driveID, dailyFolderID, err := openDailyFolder(context.Background(), o.SharedDriveName, o.VaultFolder)
	if err != nil {
		return err
	}
	attachmentsID, err := findDriveFolder(srv, driveID, dailyFolderID, "attachments")
	if err != nil {
		return fmt.Errorf("find attachments folder: %w", err)
	}

	var files []*drive.File
	err = srv.Files.List().
		Q(fmt.Sprintf(`"%s" in parents and mimeType = "image/png" and trashed = false`, attachmentsID)).
		Corpora("drive").
		DriveId(driveID).
		IncludeItemsFromAllDrives(true).
		SupportsAllDrives(true).
		Fields("nextPageToken, files(id, name, appProperties)").
		Pages(context.Background(), func(page *drive.FileList) error {
			files = append(files, page.Files...)
			return nil
		})
	if err != nil {
		return fmt.Errorf("list attachments: %w", err)
	}

	var failed int
	var before, after int
	for _, f := range files {
		if f.AppProperties[optimizedProperty] != "" {
			continue
		}
		in, out, err := o.optimize(srv, f)
		if err != nil {
			log.Printf("optimize %s: %v", f.Name, err)
			failed++
			continue
		}
		fmt.Printf("Optimized %s: %d KB -> %d KB\n", f.Name, in/1000, out/1000)
		before += in
		after += out
	}
	if before > 0 {
		fmt.Printf("Total: %d KB -> %d KB\n", before/1000, after/1000)
	}
	if failed > 0 {
		return fmt.Errorf("%d attachments could not be optimized", failed)
	}
	return nil
}

// optimize replaces the content of f with an optimized version, unless that
// would not be smaller, and marks f as optimized. It returns the sizes before
// and after.
func (o *OptimizeAttachmentsCmd) optimize(srv *drive.Service, f *drive.File) (before, after int, err error) {
	resp, err := srv.Files.Get(f.Id).SupportsAllDrives(true).Download()
	if err != nil {
		return 0, 0, fmt.Errorf("download: %w", err)
	}
	data, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return 0, 0, fmt.Errorf("download: %w", err)
	}

	out, err := optimizePNG(data)
	if err != nil {
		return 0, 0, err
	}
	if len(out) >= len(data) {
		out = nil
	}
	after = len(data)
	if out != nil {
		after = len(out)
	}
	if o.DryRun {
		return len(data), after, nil
	}

	update := srv.Files.Update(f.Id, &drive.File{AppProperties: map[string]string{optimizedProperty: "1"}}).SupportsAllDrives(true)
	if out != nil {
		update = update.Media(bytes.NewReader(out), googleapi.ContentType("image/png"))
	}
	if _, err := update.Do(); err != nil {
		return 0, 0, fmt.Errorf("update: %w", err)
	}
	return len(data), after, nil
}

// optimizePNG scales a PNG down to at most maxAttachmentWidth pixels wide,
// keeping its aspect ratio, and quantizes it with pngquant. When pngquant
// cannot reach acceptable quality, it returns the scaled image losslessly.
func optimizePNG(data []byte) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	if b := img.Bounds(); b.Dx() > maxAttachmentWidth {
		h := max(1, (b.Dy()*maxAttachmentWidth+b.Dx()/2)/b.Dx())
		dst := image.NewNRGBA(image.Rect(0, 0, maxAttachmentWidth, h))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
		img = dst
	}

	var in bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&in, img); err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	var out, stderr bytes.Buffer
	cmd := exec.Command("pngquant", "--quality", "70-95", "--speed", "3", "--strip", "-")
	cmd.Stdin = &in
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err = cmd.Run()
	// pngquant exits with 99 when the result would fall below the minimum quality.
	if exitErr := (*exec.ExitError)(nil); errors.As(err, &exitErr) && exitErr.ExitCode() == 99 {
		out.Reset()
		if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, img); err != nil {
			return nil, fmt.Errorf("encode: %w", err)
		}
		return out.Bytes(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("pngquant: %w: %s", err, stderr.Bytes())
	}

	if _, err := png.DecodeConfig(bytes.NewReader(out.Bytes())); err != nil {
		return nil, fmt.Errorf("pngquant output: %w", err)
	}
	return out.Bytes(), nil
}
