package reflect

import (
	"reflect"
	"unsafe"
)

type objectIdentity struct {
	typ     reflect.Type
	pointer unsafe.Pointer
	length  int
}

type CycleDetector struct {
	active map[objectIdentity]struct{}
}

func NewCycleDetector() *CycleDetector {
	return &CycleDetector{active: make(map[objectIdentity]struct{})}
}

func (this *CycleDetector) Enter(value reflect.Value) bool {
	identity, identifiable := this.getObjectIdentity(value)
	if !identifiable {
		return true
	}
	if _, exists := this.active[identity]; exists {
		return false
	}
	this.active[identity] = struct{}{}
	return true
}

func (this *CycleDetector) Leave(value reflect.Value) {
	identity, identifiable := this.getObjectIdentity(value)
	if identifiable {
		delete(this.active, identity)
	}
}

func (this *CycleDetector) getObjectIdentity(value reflect.Value) (objectIdentity, bool) {
	for value.Kind() == reflect.Interface && !value.IsNil() {
		value = value.Elem()
	}

	switch value.Kind() {
	case reflect.Pointer, reflect.Map:
		if !value.IsNil() {
			return objectIdentity{typ: value.Type(), pointer: value.UnsafePointer()}, true
		}
	case reflect.Slice:
		if value.Len() > 0 {
			return objectIdentity{typ: value.Type(), pointer: value.UnsafePointer(), length: value.Len()}, true
		}
	}
	return objectIdentity{}, false
}
