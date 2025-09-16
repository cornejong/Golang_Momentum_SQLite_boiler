package validator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

const (
	emailPattern   = `^[^\s@]+@[^\s@]+\.[^\s@]+$`
	numberPattern  = `^[0-9]+$`
	datePatternDMY = `^(0[1-9]|[1-2][0-9]|3[0-1])-(0[1-9]|1[0-2])-[0-9]{4}$`
	datePatternYMD = `^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[1-2][0-9]|3[0-1])$`
)

func ValidateStruct(s interface{}) map[string]string {
	validationErrors := make(map[string]string)

	v := reflect.ValueOf(s)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		validationErrors["struct"] = "expected a pointer to a struct"
		return validationErrors
	}

	v = v.Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i).Interface()

		jsonTag := field.Tag.Get("json")
		fieldName := field.Name

		if jsonTag != "" && jsonTag != "-" {
			jsonParts := strings.Split(jsonTag, ",")
			fieldName = jsonParts[0]
		}

		tag := field.Tag.Get("validator")
		if tag == "" {
			continue
		}

		label := field.Tag.Get("label")
		if label == "" {
			label = field.Name
		}

		if err := validateField(value, label, tag); err != nil {
			validationErrors[fieldName] = err.Error()
		}
	}
	return validationErrors
}

func validateField(value interface{}, label string, tag string) error {
	rules := strings.Split(tag, ",")
	for _, rule := range rules {
		parts := strings.SplitN(rule, "=", 2)
		ruleName := parts[0]
		var ruleValue string
		if len(parts) == 2 {
			ruleValue = parts[1]
		}

		switch ruleName {
		case "required":
			if isEmpty(value) {
				return errors.New(label + " is verplicht")
			}
		case "email":
			if !matchPattern(fmt.Sprint(value), emailPattern) {
				return errors.New(label + " moet een valide emailadres bevatten")
			}
		case "min":
			minValue, err := strconv.Atoi(ruleValue)
			if err != nil {
				return fmt.Errorf("invalid min value: %s", ruleValue)
			}
			if value.(int) < minValue {
				return fmt.Errorf(label+" moet minimaal %d zijn", minValue)
			}
		case "max":
			maxValue, err := strconv.Atoi(ruleValue)
			if err != nil {
				return fmt.Errorf("invalid max value: %s", ruleValue)
			}
			if value.(int) > maxValue {
				return fmt.Errorf(label+" mag maximaal %d zijn", maxValue)
			}
		case "minLength":
			minLength, err := strconv.Atoi(ruleValue)
			if err != nil {
				return fmt.Errorf("invalid minLength value: %s", ruleValue)
			}
			if len(fmt.Sprint(value)) < minLength {
				return fmt.Errorf(label+" moet minimaal %d karakters bevatten", minLength)
			}
		case "maxLength":
			maxLength, err := strconv.Atoi(ruleValue)
			if err != nil {
				return fmt.Errorf("invalid maxLength value: %s", ruleValue)
			}
			if len(fmt.Sprint(value)) > maxLength {
				return fmt.Errorf(label+" mag maximaal %d karakters bevatten", maxLength)
			}
		case "enum":
			allowedValues := strings.Split(ruleValue, "|")
			if !contains(allowedValues, fmt.Sprint(value)) {
				return fmt.Errorf(label+" moet een van de volgende waardes zijn: %v", allowedValues)
			}
		case "pattern":
			if !matchPattern(fmt.Sprint(value), ruleValue) {
				return errors.New(label + " voldoet niet aan het validatie patroon")
			}
		}
	}
	return nil
}

func isEmpty(value interface{}) bool {
	return value == nil || reflect.DeepEqual(value, reflect.Zero(reflect.TypeOf(value)).Interface())
}

func matchPattern(value, pattern string) bool {
	matched, _ := regexp.MatchString(pattern, value)
	return matched
}

func contains(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}
