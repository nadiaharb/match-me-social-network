package utility

import (
	"bytes"
	"match-me-web/internal"
	"net/http"
	"strconv"
	"strings"
)

// parse PSQL integer array into  slice of integers
func ParseIntArray(arrStr string) ([]int, error) {
	var result []int

	// Remove curly braces and split by comma
	arrStr = strings.Trim(arrStr, "{}")
	if arrStr == "" {
		return result, nil
	}

	arr := strings.Split(arrStr, ",")
	for _, str := range arr {
		num, err := strconv.Atoi(strings.TrimSpace(str))
		if err != nil {
			return nil, err
		}
		result = append(result, num)
	}

	return result, nil
}

// format  slice of ints into PSQL integer array format
func FormatIntArray(arr []int) string {
	var buf bytes.Buffer
	buf.WriteString("{")
	for i, num := range arr {
		if i > 0 {
			buf.WriteString(",")
		}
		buf.WriteString(strconv.Itoa(num))
	}
	buf.WriteString("}")
	return buf.String()
}

func ConvertToInt(value string, w http.ResponseWriter) (int, error) {

	userID, err := strconv.Atoi(value)
	if err != nil {
		internal.Logger.Printf("Error: %v\nInvalid user ID: %v", err, userID)
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return 0, err
	}

	return userID, nil
}

// Unused right now
func ExtractErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	errStr := err.Error()
	parts := strings.SplitN(errStr, ":", 2)

	if len(parts) < 2 {
		return errStr
	}

	return strings.TrimSpace(parts[1])
}
func ContainsId(slice []int, key int) bool {
	for _, item := range slice {
		if item == key {
			return true
		}
	}
	return false
}
