package validation

import (
	"fmt"
	"path/filepath"
	"sort"

	"github.com/mergewayhq/mergeway-cli/internal/config"
	"github.com/mergewayhq/mergeway-cli/internal/fileutil"
	"github.com/mergewayhq/mergeway-cli/internal/okf"
)

type includeMatch struct {
	include config.IncludeDefinition
	path    string
}

func collectObjects(root string, cfg *config.Config, ops fileutil.Ops) (map[string]*typeObjects, []Error) {
	result := make(map[string]*typeObjects)
	var errs []Error

	for _, typeDef := range cfg.Types {
		records, recordErrs := loadTypeObjects(root, typeDef, ops)
		if len(recordErrs) > 0 {
			errs = append(errs, recordErrs...)
		}

		if len(records) > 0 {
			result[typeDef.Name] = &typeObjects{objects: records}
		} else if result[typeDef.Name] == nil {
			result[typeDef.Name] = &typeObjects{objects: []*rawObject{}}
		}
	}

	return result, errs
}

func loadTypeObjects(root string, typeDef *config.TypeDefinition, ops fileutil.Ops) ([]*rawObject, []Error) {
	matches, collectErrs := resolveIncludeMatches(root, typeDef, ops)
	if len(collectErrs) > 0 {
		return nil, collectErrs
	}

	var records []*rawObject
	var errs []Error

	for _, match := range matches {
		parsed, err := parseDataFile(match.path, typeDef.Name, match.include.Selector, ops)
		if err != nil {
			errs = append(errs, Error{
				Phase:   PhaseFormat,
				Type:    typeDef.Name,
				File:    relPath(root, match.path),
				Message: err.Error(),
			})
			continue
		}

		if parsed == nil {
			continue
		}

		if parsed.TypeName != typeDef.Name {
			errs = append(errs, Error{
				Phase:   PhaseFormat,
				Type:    typeDef.Name,
				File:    relPath(root, match.path),
				Message: fmt.Sprintf("file declares type %q", parsed.TypeName),
			})
			continue
		}

		if parsed.Multi && typeDef.Identifier.IsPath() {
			errs = append(errs, Error{
				Phase:   PhaseSchema,
				Type:    typeDef.Name,
				File:    relPath(root, match.path),
				Message: fmt.Sprintf("identifier %q cannot be used with files containing multiple objects", config.PathIdentifierField),
			})
			continue
		}

		if parsed.Multi {
			for idx, item := range parsed.Items {
				fields, err := fieldsWithDerivedValues(typeDef, relPath(root, match.path), item)
				if err != nil {
					errs = append(errs, Error{
						Phase:   PhaseSchema,
						Type:    typeDef.Name,
						File:    relPath(root, match.path),
						Message: err.Error(),
					})
					continue
				}
				records = append(records, &rawObject{
					typeDef: typeDef,
					file:    relPath(root, match.path),
					source:  relPath(root, match.path),
					index:   idx,
					data:    fields,
				})
			}
			continue
		}

		fields, err := fieldsWithDerivedValues(typeDef, relPath(root, match.path), parsed.Single)
		if err != nil {
			errs = append(errs, Error{
				Phase:   PhaseSchema,
				Type:    typeDef.Name,
				File:    relPath(root, match.path),
				Message: err.Error(),
			})
			continue
		}

		records = append(records, &rawObject{
			typeDef: typeDef,
			file:    relPath(root, match.path),
			source:  relPath(root, match.path),
			index:   -1,
			data:    fields,
		})
	}

	source := relPath(root, typeDef.Source)
	for idx, item := range typeDef.InlineData {
		label := source
		if label == "" {
			label = typeDef.Source
		}
		label = fmt.Sprintf("%s (inline %d)", label, idx+1)
		records = append(records, &rawObject{
			typeDef: typeDef,
			file:    label,
			source:  "",
			index:   -1,
			data:    cloneMap(item),
			inline:  true,
		})
	}

	return records, errs
}

func resolveIncludeMatches(root string, typeDef *config.TypeDefinition, ops fileutil.Ops) ([]includeMatch, []Error) {
	seen := make(map[string]struct{})
	var matches []includeMatch

	for _, include := range typeDef.Include {
		pattern := include.Path
		if pattern == "" {
			continue
		}

		absPattern := filepath.Join(root, filepath.Clean(pattern))
		globbed, err := ops.Glob(absPattern)
		if err != nil {
			return nil, []Error{Error{
				Phase:   PhaseFormat,
				Type:    typeDef.Name,
				File:    relPath(root, absPattern),
				Message: fmt.Sprintf("invalid glob pattern: %v", err),
			}}
		}

		sort.Strings(globbed)

		for _, path := range globbed {
			if okf.IsReserved(path) {
				continue
			}

			key := include.Path + "\x00" + include.Selector + "\x00" + path
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			matches = append(matches, includeMatch{include: include, path: path})
		}
	}

	return matches, nil
}
