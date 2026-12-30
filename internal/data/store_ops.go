package data

import (
	"errors"
	"fmt"
	"sort"

	"github.com/mergewayhq/mergeway-cli/internal/config"
	"github.com/mergewayhq/mergeway-cli/internal/okf"
)

// List returns sorted identifiers for the specified type.
func (s *Store) List(typeName string) ([]string, error) {
	typeDef, err := s.requireType(typeName)
	if err != nil {
		return nil, err
	}

	objects, err := s.loadAll(typeDef)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(objects))
	for _, obj := range objects {
		ids = append(ids, obj.ID)
	}

	sort.Strings(ids)
	return ids, nil
}

// ListExact returns sorted identifiers for objects declared exactly as the specified type.
func (s *Store) ListExact(typeName string) ([]string, error) {
	objects, err := s.LoadExactAll(typeName)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(objects))
	for _, obj := range objects {
		ids = append(ids, obj.ID)
	}

	sort.Strings(ids)
	return ids, nil
}

// Get returns the object by identifier.
func (s *Store) Get(typeName, id string) (*Object, error) {
	if id == "" {
		return nil, errors.New("data: id is required")
	}
	typeDef, err := s.requireType(typeName)
	if err != nil {
		return nil, err
	}
	id, err = normalizeLookupID(typeDef, id)
	if err != nil {
		return nil, err
	}

	loc, err := s.findObject(typeDef, id)
	if err != nil {
		return nil, err
	}
	if loc == nil {
		return nil, fmt.Errorf("data: %s %q not found", typeName, id)
	}

	obj := loc.cloneObject()
	concreteType, err := s.requireType(loc.TypeName)
	if err != nil {
		return nil, err
	}
	fields, err := s.fieldsWithDerivedValues(concreteType, obj.File, obj.Fields)
	if err != nil {
		return nil, err
	}
	obj.Fields = fields
	return obj, nil
}

// GetExact returns the object by identifier, restricting the lookup to objects declared exactly as typeName.
func (s *Store) GetExact(typeName, id string) (*Object, error) {
	if id == "" {
		return nil, errors.New("data: id is required")
	}
	typeDef, err := s.requireType(typeName)
	if err != nil {
		return nil, err
	}
	id, err = normalizeLookupID(typeDef, id)
	if err != nil {
		return nil, err
	}

	loc, err := s.findExactObject(typeDef, id)
	if err != nil {
		return nil, err
	}
	if loc == nil {
		return nil, fmt.Errorf("data: %s %q not found", typeName, id)
	}

	obj := loc.cloneObject()
	fields, err := s.fieldsWithDerivedValues(typeDef, obj.File, obj.Fields)
	if err != nil {
		return nil, err
	}
	obj.Fields = fields
	return obj, nil
}

// LoadAll retrieves all objects of a type.
func (s *Store) LoadAll(typeName string) ([]*Object, error) {
	typeDef, err := s.requireType(typeName)
	if err != nil {
		return nil, err
	}

	objs, err := s.loadAll(typeDef)
	if err != nil {
		return nil, err
	}

	result := make([]*Object, len(objs))
	for i, obj := range objs {
		result[i] = obj.clone()
	}
	return result, nil
}

// LoadExactAll retrieves all objects declared exactly as typeName.
func (s *Store) LoadExactAll(typeName string) ([]*Object, error) {
	typeDef, err := s.requireType(typeName)
	if err != nil {
		return nil, err
	}

	objs, err := s.loadExactAll(typeDef)
	if err != nil {
		return nil, err
	}

	result := make([]*Object, len(objs))
	for i, obj := range objs {
		result[i] = obj.clone()
	}
	return result, nil
}

// Create writes a new object to disk.
func (s *Store) Create(typeName string, fields map[string]any) (*Object, error) {
	return s.CreateAt(typeName, fields, "")
}

// CreateAt writes a new object to disk, optionally at an explicit
// workspace-relative target that matches a writable include.
func (s *Store) CreateAt(typeName string, fields map[string]any, targetPath string) (*Object, error) {
	typeDef, err := s.requireType(typeName)
	if err != nil {
		return nil, err
	}

	idValue, normalizedID, err := extractIdentifierValue(typeDef, fields)
	if err != nil {
		return nil, fmt.Errorf("data: %s create: %w", typeName, err)
	}
	if targetPath != "" && typeDef.Identifier.IsPath() {
		normalizedTarget, err := normalizePathIdentifier(targetPath)
		if err != nil {
			return nil, fmt.Errorf("data: create target: %w", err)
		}
		if normalizedTarget != idValue {
			return nil, fmt.Errorf("data: --id %q and --target %q must match for path identifiers", idValue, targetPath)
		}
	}

	if loc, err := s.findHierarchyObject(typeDef, idValue); err != nil {
		return nil, err
	} else if loc != nil {
		return nil, fmt.Errorf("data: %s %q already exists", typeName, idValue)
	}

	var target *createTarget
	if targetPath == "" {
		target, err = s.chooseCreateTarget(typeDef, idValue)
	} else {
		target, err = s.chooseExplicitCreateTarget(typeDef, targetPath)
	}
	if err != nil {
		return nil, err
	}

	if okf.IsReserved(target.Path) {
		return nil, fmt.Errorf("data: %s is reserved by OKF", target.Path)
	}

	if target.Format == formatOKF {
		target.Multi = false
		if _, err := s.ops.Stat(target.Path); err == nil {
			return nil, fmt.Errorf("data: create target %s already exists", target.Path)
		} else if !errors.Is(err, errFileNotFound) {
			return nil, err
		}
	}

	doc, err := s.loadFile(target.Path, typeDef.Name, "")
	if err != nil && !errors.Is(err, errFileNotFound) {
		return nil, err
	}
	if !target.Multi && doc != nil {
		return nil, fmt.Errorf("data: create target %s already exists", target.Path)
	}

	normalized := cleanFieldsForType(typeDef, fields)
	if !typeDef.Identifier.IsPath() {
		idField := typeDef.Identifier.Field
		normalized[idField] = normalizedID
	}

	if target.Multi {
		fi := doc
		if fi == nil {
			fi = &fileContent{TypeName: typeDef.Name, Format: target.Format, Multi: true}
		}
		if fi.TypeName == "" {
			fi.TypeName = typeDef.Name
		}
		if fi.TypeName != typeDef.Name {
			return nil, fmt.Errorf("data: file %s declared type %s; expected %s", target.Path, fi.TypeName, typeDef.Name)
		}
		fi.Path = target.Path
		if fi.Items == nil {
			fi.Items = make([]map[string]any, 0)
		}
		fi.Items = append(fi.Items, cloneMap(normalized))
		if err := s.writeFile(target.Path, fi); err != nil {
			return nil, err
		}
		returnFields, err := s.fieldsWithDerivedValues(typeDef, target.Path, normalized)
		if err != nil {
			return nil, err
		}
		return &Object{
			Type:     typeDef.Name,
			ID:       idValue,
			Fields:   returnFields,
			File:     target.Path,
			ReadOnly: false,
		}, nil
	}

	if err := s.writeSingle(target.Path, target.Format, typeDef.Name, normalized); err != nil {
		return nil, err
	}
	returnFields, err := s.fieldsWithDerivedValues(typeDef, target.Path, normalized)
	if err != nil {
		return nil, err
	}

	return &Object{
		Type:     typeDef.Name,
		ID:       idValue,
		Fields:   returnFields,
		File:     target.Path,
		ReadOnly: false,
	}, nil
}

// Update replaces or merges an object on disk.
func (s *Store) Update(typeName, id string, fields map[string]any, merge bool) (*Object, error) {
	typeDef, err := s.requireType(typeName)
	if err != nil {
		return nil, err
	}
	id, err = normalizeLookupID(typeDef, id)
	if err != nil {
		return nil, err
	}

	loc, err := s.findExactObject(typeDef, id)
	if err != nil {
		return nil, err
	}
	if loc == nil {
		return nil, fmt.Errorf("data: %s %q not found", typeName, id)
	}
	if loc.Inline {
		return nil, fmt.Errorf("data: %s %q is defined inline and cannot be modified", typeName, id)
	}
	if loc.ReadOnly {
		return nil, fmt.Errorf("data: %s %q is sourced via selector include and cannot be modified", typeName, id)
	}
	if err := s.ensureWorkspaceWritablePath(typeDef, id, loc.FilePath); err != nil {
		return nil, err
	}

	updated := cloneMap(loc.Object)
	if merge {
		mergeMaps(updated, fields)
	} else {
		updated = cleanFieldsForType(typeDef, fields)
	}

	if !typeDef.Identifier.IsPath() {
		idField := typeDef.Identifier.Field
		idFieldDef := typeDef.Fields[idField]
		var normalizedID any = id
		if idFieldDef != nil {
			converted, err := coerceIdentifierValue(idFieldDef.Type, idField, id)
			if err != nil {
				return nil, fmt.Errorf("data: %s update: %w", typeName, err)
			}
			normalizedID = converted
		}
		updated[idField] = normalizedID
	}
	removeTypeKeys(updated)
	removeDerivedFieldKeys(typeDef, updated)

	if loc.Multi {
		loc.File.Items[loc.Index] = cloneMap(updated)
		if err := s.writeFile(loc.FilePath, loc.File); err != nil {
			return nil, err
		}
		returnFields, err := s.fieldsWithDerivedValues(typeDef, loc.FilePath, updated)
		if err != nil {
			return nil, err
		}
		return &Object{
			Type:     typeDef.Name,
			ID:       id,
			Fields:   returnFields,
			File:     loc.FilePath,
			ReadOnly: false,
		}, nil
	}

	if err := s.writeSingle(loc.FilePath, loc.Format, typeDef.Name, updated); err != nil {
		return nil, err
	}
	returnFields, err := s.fieldsWithDerivedValues(typeDef, loc.FilePath, updated)
	if err != nil {
		return nil, err
	}

	return &Object{
		Type:     typeDef.Name,
		ID:       id,
		Fields:   returnFields,
		File:     loc.FilePath,
		ReadOnly: false,
	}, nil
}

// Delete removes an object from disk.
func (s *Store) Delete(typeName, id string) error {
	typeDef, err := s.requireType(typeName)
	if err != nil {
		return err
	}
	id, err = normalizeLookupID(typeDef, id)
	if err != nil {
		return err
	}

	loc, err := s.findExactObject(typeDef, id)
	if err != nil {
		return err
	}
	if loc == nil {
		return fmt.Errorf("data: %s %q not found", typeName, id)
	}
	if loc.Inline {
		return fmt.Errorf("data: %s %q is defined inline and cannot be modified", typeName, id)
	}
	if loc.ReadOnly {
		return fmt.Errorf("data: %s %q is sourced via selector include and cannot be modified", typeName, id)
	}
	if err := s.ensureWorkspaceWritablePath(typeDef, id, loc.FilePath); err != nil {
		return err
	}

	if loc.Multi {
		items := loc.File.Items
		loc.File.Items = append(items[:loc.Index], items[loc.Index+1:]...)
		if len(loc.File.Items) == 0 {
			return s.removeFile(loc.FilePath)
		}
		return s.writeFile(loc.FilePath, loc.File)
	}

	return s.removeFile(loc.FilePath)
}

func normalizeLookupID(typeDef *config.TypeDefinition, id string) (string, error) {
	if typeDef == nil || !typeDef.Identifier.IsPath() {
		return id, nil
	}
	return normalizeDiscoveredPathIdentifier(id)
}

func (s *Store) ensureWorkspaceWritablePath(typeDef *config.TypeDefinition, id, path string) error {
	if typeDef == nil || !typeDef.Identifier.IsPath() || path == "" {
		return nil
	}

	ok, err := pathWithinRoot(s.root, path)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	// External-root records stay readable for debugging and export, but write
	// commands remain workspace-scoped so they do not modify sibling trees.
	return fmt.Errorf("data: %s %q lives outside the workspace root and cannot be modified", typeDef.Name, id)
}
