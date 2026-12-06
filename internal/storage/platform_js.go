//go:build js && wasm

package storage

import "syscall/js"

const storageKey = "voidstrike.save.v1"

func readSave() (raw []byte) {
	defer func() {
		if recover() != nil {
			raw = nil
		}
	}()
	value := js.Global().Get("localStorage").Call("getItem", storageKey)
	if value.IsNull() || value.IsUndefined() {
		return nil
	}
	return []byte(value.String())
}

func writeSave(raw []byte) (err error) {
	defer func() {
		if recover() != nil {
			err = errStorageUnavailable
		}
	}()
	js.Global().Get("localStorage").Call("setItem", storageKey, string(raw))
	return nil
}

type storageError string

func (e storageError) Error() string { return string(e) }

const errStorageUnavailable = storageError("local storage unavailable")
