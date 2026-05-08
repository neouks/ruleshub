package initializer

import (
	"context"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"ruleshub/internal/model"
	"ruleshub/internal/service"

	"gopkg.in/yaml.v3"
)

type Initializer struct {
	pocService  *service.POCService
	fpService   *service.FingerprintService
	dictService *service.DictionaryService
}

func NewInitializer(pocService *service.POCService, fpService *service.FingerprintService, dictService *service.DictionaryService) *Initializer {
	return &Initializer{
		pocService:  pocService,
		fpService:   fpService,
		dictService: dictService,
	}
}

func (i *Initializer) Run(pocDir, fpDir, dictDir, source string) error {
	ctx := context.Background()

	// 1. POCs
	if pocDir != "" {
		if _, err := os.Stat(pocDir); err == nil {
			if err := i.ImportPOCs(ctx, pocDir, source); err != nil {
				slog.Error("Failed to import POCs", slog.String("error", err.Error()))
			}
		} else {
			slog.Warn("POC directory not found", slog.String("path", pocDir))
		}
	}

	// 2. Fingerprints
	if fpDir != "" {
		if _, err := os.Stat(fpDir); err == nil {
			if err := i.ImportFingerprints(ctx, fpDir); err != nil {
				slog.Error("Failed to import Fingerprints", slog.String("error", err.Error()))
			}
		} else {
			slog.Warn("Fingerprint directory not found", slog.String("path", fpDir))
		}
	}

	// 3. Dictionaries
	if dictDir != "" {
		if _, err := os.Stat(dictDir); err == nil {
			if err := i.ImportDictionaries(ctx, dictDir); err != nil {
				slog.Error("Failed to import Dictionaries", slog.String("error", err.Error()))
			}
		} else {
			slog.Warn("Dictionary directory not found", slog.String("path", dictDir))
		}
	}

	return nil
}

func (i *Initializer) ImportPOCs(ctx context.Context, dir string, source string) error {
	// slog.Info("Importing POCs...", slog.String("dir", dir))
	count := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !isYAMLFile(path) {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			slog.Warn("Failed to read POC file", slog.String("path", path), slog.String("error", err.Error()))
			return nil
		}

		// Calculate relative path for FilePath field
		relPath, _ := filepath.Rel(dir, path)

		if _, err := i.pocService.CreatePOC(ctx, string(content), source, relPath); err != nil {
			// Duplicate error is likely common if re-running init, maybe suppress or log debug
			// Assuming CreatePOC returns error on duplicate
			if !strings.Contains(err.Error(), "duplicate") { // simple check
				slog.Warn("Failed to create POC", slog.String("path", path), slog.String("error", err.Error()))
			}
		} else {
			count++
		}
		return nil
	})
	// slog.Info("POC Import Finished", slog.Int("imported", count))
	return err
}

func isYAMLFile(path string) bool {
	ext := filepath.Ext(path)
	return strings.EqualFold(ext, ".yaml") || strings.EqualFold(ext, ".yml")
}

func (i *Initializer) ImportFingerprints(ctx context.Context, dir string) error {
	// slog.Info("Importing Fingerprints...", slog.String("dir", dir))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		// Try to parse as dict format first (name: {dsl: [...]})
		fpsDict := make(map[string]struct {
			DSL       model.FlexibleStringSlice `yaml:"dsl"`
			Tags      model.FlexibleStringSlice `yaml:"tags"`
			Path      model.FlexibleStringSlice `yaml:"path"`
			Condition string                    `yaml:"condition"`
		})
		if err := yaml.Unmarshal(content, &fpsDict); err == nil && len(fpsDict) > 0 {
			// Successfully parsed as dict format
			count := 0
			for name, fp := range fpsDict {
				if len(fp.DSL) == 0 {
					continue
				}

				if _, err := i.fpService.CreateFingerprint(ctx, name, []string(fp.DSL), []string(fp.Tags), []string(fp.Path), fp.Condition); err != nil && !strings.Contains(err.Error(), "duplicate") {
					slog.Warn("Failed to create fingerprint",
						slog.String("name", name),
						slog.String("error", err.Error()))
				} else if err == nil {
					count++
				}
			}
			// slog.Info("Imported fingerprints from file", slog.String("file", entry.Name()), slog.Int("count", count))
			continue
		}

		// Fallback to array format []
		var fps []struct {
			Name      string                    `json:"name" yaml:"name"`
			DSL       model.FlexibleStringSlice `json:"dsl" yaml:"dsl"`
			Tags      model.FlexibleStringSlice `json:"tags" yaml:"tags"`
			Path      model.FlexibleStringSlice `json:"path" yaml:"path"`
			Condition string                    `json:"condition" yaml:"condition"`
		}

		if err := yaml.Unmarshal(content, &fps); err != nil {
			slog.Warn("Failed to parse fingerprint file", slog.String("path", path), slog.String("error", err.Error()))
			continue
		}

		count := 0
		for _, fp := range fps {
			if len(fp.DSL) == 0 {
				slog.Warn("Skipping fingerprint with empty DSL", slog.String("name", fp.Name))
				continue
			}

			if _, err := i.fpService.CreateFingerprint(ctx, fp.Name, []string(fp.DSL), []string(fp.Tags), []string(fp.Path), fp.Condition); err == nil {
				count++
			} else if !strings.Contains(err.Error(), "duplicate") {
				slog.Warn("Failed to create fingerprint",
					slog.String("name", fp.Name),
					slog.String("error", err.Error()))
			}
		}
		// slog.Info("Imported fingerprints from file", slog.String("file", entry.Name()), slog.Int("count", count))
	}
	return nil
}

func (i *Initializer) ImportDictionaries(ctx context.Context, dir string) error {
	// slog.Info("Importing Dictionaries...", slog.String("dir", dir))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		lines := strings.Split(string(content), "\n")
		var validLines []string
		for _, l := range lines {
			if t := strings.TrimSpace(l); t != "" {
				validLines = append(validLines, t)
			}
		}

		name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))

		if _, err := i.dictService.CreateDictionary(ctx, name, "general", "Imported from "+entry.Name(), validLines, string(content)); err != nil {
			if !strings.Contains(err.Error(), "duplicate") {
				slog.Warn("Failed to create dictionary", slog.String("name", name), slog.String("error", err.Error()))
			}
		} else {
			// slog.Info("Imported dictionary", slog.String("name", name), slog.Int("count", len(validLines)))
		}
	}
	return nil
}
