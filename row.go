package main

import (
	"errors"
	"slices"
)

type Schema struct {
	Table string
	Cols  []Column
	PKey  []int // indexes of primary key columns
}

type Column struct {
	Name string
	Type CellType
}

type Row []Cell

func (schema *Schema) NewRow() Row {
	return make(Row, len(schema.Cols))
}

func (row Row) EncodeKey(schema *Schema) (key []byte) {
	key = append(key, []byte(schema.Table)...)
	key = append(key, 0x00)

	if len(row) != len(schema.Cols) {
		panic("Number of columns from row different from number of columns in schema")
	}

	for _, idx := range schema.PKey {
		cell := row[idx]

		if cell.Type != schema.Cols[idx].Type {
			panic("Column type in row different from column type in schema")
		}

		key = cell.Encode(key)
	}

	return key
}

func (row Row) EncodeVal(schema *Schema) (val []byte) {
	if len(row) != len(schema.Cols) {
		panic("Number of columns from row different from number of columns in schema")
	}

	for idx, _ := range schema.Cols {
		if slices.Contains(schema.PKey, idx) {
			continue
		}
		cell := row[idx]
		if cell.Type != schema.Cols[idx].Type {
			panic("Column type in row different from column type in schema")
		}
		val = cell.Encode(val)
	}

	return val
}

func (row Row) DecodeKey(schema *Schema, key []byte) (err error) {
	if len(row) != len(schema.Cols) {
		panic("Number of columns from row different from number of columns in schema")
	}

	if len(key) < len(schema.Table)+1 {
		return errors.New("Key length is insufficient")
	}

	tableName := string(key[:len(schema.Table)])
	if schema.Table != tableName {
		return errors.New("Retrieved table name from key is different from schema table name")
	}

	keyData := key[len(schema.Table)+1:]

	for _, idx := range schema.PKey {
		cell := Cell{}
		cell.Type = schema.Cols[idx].Type
		keyData, err = cell.Decode(keyData)
		if err != nil {
			return err
		}
		row[idx] = cell
	}

	if len(keyData) != 0 {
		return errors.New("Trailling key data after decode")
	}

	return nil

}

func (row Row) DecodeVal(schema *Schema, val []byte) (err error) {
	if len(row) != len(schema.Cols) {
		panic("Number of columns from row different from number of columns in schema")
	}

	for idx, _ := range schema.Cols {
		if slices.Contains(schema.PKey, idx) {
			continue
		}
		cell := Cell{}
		cell.Type = schema.Cols[idx].Type
		val, err = cell.Decode(val)
		if err != nil {
			return err
		}

		row[idx] = cell
	}

	if len(val) != 0 {
		return errors.New("Trailling val data after decode")
	}

	return nil
}

// QzBQWVJJOUhU https://trialofcode.org/
