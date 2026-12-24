package hw09structvalidator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type ValidationError struct {
	Field string
	Err   error
}

type ValidationErrors []ValidationError

var ErrStrValidation = errors.New("string validation error")

var ErrIntValidation = errors.New("int validation error")

const validateTagName string = "validate"

func (v ValidationErrors) Error() string {
	var builder strings.Builder
	if len(v) > 0 {
		for _, vr := range v[:len(v)-1] {
			_, err := fmt.Fprintf(&builder, "%s - %v, ", vr.Field, vr.Err)
			if err != nil {
				return err.Error() + " " + builder.String()
			}
		}
		_, err := fmt.Fprintf(&builder, "%s - %v", v[len(v)-1].Field, v[len(v)-1].Err)
		if err != nil {
			return err.Error() + " " + builder.String()
		}
	}
	return builder.String()
}

func unwrapType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return t
}

func intValidate(i reflect.Value, rule string) error {
	switch {
	case strings.HasPrefix(rule, "min:"):
		var minV int
		n, _ := fmt.Sscanf(rule, "min:%d", &minV)
		if n != 1 {
			return nil
		}
		if i.Int() < int64(minV) {
			return fmt.Errorf("%w: value cannot be less than %d", ErrIntValidation, minV)
		}
	case strings.HasPrefix(rule, "max:"):
		var maxV int
		n, _ := fmt.Sscanf(rule, "max:%d", &maxV)
		if n != 1 {
			return nil
		}
		if i.Int() > int64(maxV) {
			return fmt.Errorf("%w: value cannot be greater than %d", ErrIntValidation, maxV)
		}
	case strings.HasPrefix(rule, "in:"):
		rawInts, _ := strings.CutPrefix(rule, "in:")
		if rawInts == "" {
			return nil
		}
		setInts := strings.Split(rawInts, ",")
		if len(setInts) == 0 {
			return nil
		}
		gotV := i.Int()
		for _, sI := range setInts {
			inI, err := strconv.Atoi(sI)
			if err != nil {
				return fmt.Errorf("invalid int value in tag: %w", err)
			}
			if int64(inI) == gotV {
				return nil
			}
		}
		return fmt.Errorf("%w: value not in {%s}", ErrIntValidation, setInts)
	}
	return nil
}

func stringValidate(s reflect.Value, rule string) error {
	switch {
	case strings.HasPrefix(rule, "len:"):
		var exactLen int
		n, _ := fmt.Sscanf(rule, "len:%d", &exactLen)
		if n != 1 {
			return nil
		}
		if len([]rune(s.String())) != exactLen {
			return fmt.Errorf("%w: len of str not equal %d", ErrStrValidation, exactLen)
		}
	case strings.HasPrefix(rule, "regexp:"):
		regexStr, _ := strings.CutPrefix(rule, "regexp:")
		matched, err := regexp.Match(regexStr, []byte(s.String()))
		if err != nil {
			return fmt.Errorf("invalid regex value in tag: %w", err)
		}
		if !matched {
			return fmt.Errorf("%w: value does not match the %s", ErrStrValidation, regexStr)
		}
	case strings.HasPrefix(rule, "in:"):
		rawStrs, _ := strings.CutPrefix(rule, "in:")
		if rawStrs == "" {
			return nil
		}
		setStrs := strings.Split(rawStrs, ",")
		if len(setStrs) == 0 {
			return nil
		}
		gotStr := s.String()
		if slices.Contains(setStrs, gotStr) {
			return nil
		}
		return fmt.Errorf("%w: value not in {%s}", ErrStrValidation, setStrs)
	}
	return nil
}

func validateField(field reflect.Value, fieldName string, tag string, foundErrs *ValidationErrors) {
	rules := strings.Split(tag, "|")
	for _, rule := range rules {
		switch field.Kind() { //nolint:exhaustive
		case reflect.Int:
			err := intValidate(field, rule)
			if err != nil {
				*foundErrs = append(*foundErrs, ValidationError{Field: fieldName, Err: err})
			}
		case reflect.String:
			err := stringValidate(field, rule)
			if err != nil {
				*foundErrs = append(*foundErrs, ValidationError{Field: fieldName, Err: err})
			}
		case reflect.Slice:
			elemKind := field.Type().Elem().Kind()
			switch elemKind { //nolint:exhaustive
			case reflect.Int:
				for i := 0; i < field.Len(); i++ {
					elem := field.Index(i)
					err := intValidate(elem, rule)
					if err != nil {
						*foundErrs = append(*foundErrs, ValidationError{Field: fmt.Sprintf("%s-elem-%d", fieldName, i), Err: err})
					}
				}
			case reflect.String:
				for i := 0; i < field.Len(); i++ {
					elem := field.Index(i)
					err := stringValidate(elem, rule)
					if err != nil {
						*foundErrs = append(*foundErrs, ValidationError{Field: fmt.Sprintf("%s-elem-%d", fieldName, i), Err: err})
					}
				}
			}
		}
	}
}

func validateValue(v reflect.Value, visited map[any]struct{}, foundErrs *ValidationErrors) error {
	for v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		if v.Kind() == reflect.Ptr {
			if _, ok := visited[v.Interface()]; ok {
				return nil
			}
			visited[v.Interface()] = struct{}{}
			defer delete(visited, v.Interface())
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("got %s not a structure", v.Kind())
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		fieldType := t.Field(i)
		fieldVal := v.Field(i)
		if !fieldType.IsExported() {
			continue
		}
		if tag, ok := fieldType.Tag.Lookup(validateTagName); ok && tag != "" {
			validateField(fieldVal, fieldType.Name, tag, foundErrs)
		}
		unwrappedType := unwrapType(fieldType.Type)
		if unwrappedType.Kind() == reflect.Struct {
			validateValue(fieldVal, visited, foundErrs)
		}
	}
	return nil
}

func Validate(v any) error {
	if v == nil {
		return fmt.Errorf("got nil not a structure")
	}
	val := reflect.ValueOf(v)
	var foundErrs ValidationErrors
	visited := make(map[any]struct{})
	err := validateValue(val, visited, &foundErrs)
	if err != nil {
		return err
	}
	if len(foundErrs) > 0 {
		return foundErrs
	}
	return nil
}
