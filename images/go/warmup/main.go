package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	values := []string{"b", "a"}
	sort.Strings(values)

	data, _ := json.Marshal(values)
	var buf bytes.Buffer
	buf.Write(data)

	_, _ = io.WriteString(&buf, strings.ToUpper("x"))
	_ = errors.New("warmup")
	_ = fmt.Sprintf("%d", buf.Len())
	_ = math.Sqrt(2)
	_ = strconv.Itoa(len(values))
	_ = time.Now()
	_ = os.Getenv("HOME")
}
