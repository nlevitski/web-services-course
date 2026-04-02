package main

import (
	"bytes"
	"fmt"
	"github.com/mailru/easyjson"
	"hw3/models"
	"io"
	"os"
	"strings"
)

// вам надо написать более быструю оптимальную этой функции
func FastSearch(out io.Writer) {

	uniqueBrowsers := 0
	foundUsers := make([]string, 0)

	fileContents, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	lines := bytes.Split(fileContents, []byte("\n"))

	seenBrowsers := make(map[string]bool)
	users := make([]models.User, 0, len(lines))

	for _, line := range lines {
		var user models.User

		err := easyjson.Unmarshal(line, &user)
		if err != nil {
			panic(err)
		}
		users = append(users, user)
	}

	for i, user := range users {

		isAndroid := false
		isMSIE := false

		for _, browser := range user.Browsers {
			if strings.Contains(browser, "Android") {
				isAndroid = true
				_, ok := seenBrowsers[browser]
				if !ok {
					seenBrowsers[browser] = true
					uniqueBrowsers++
				}

			}
			if strings.Contains(browser, "MSIE") {
				isMSIE = true
				_, ok := seenBrowsers[browser]
				if !ok {
					seenBrowsers[browser] = true
					uniqueBrowsers++
				}
			}
		}

		if !(isAndroid && isMSIE) {
			continue
		}

		v := strings.Split(user.Email, "@")
		email := strings.Join(v, " [at] ")
		foundUsers = append(foundUsers, fmt.Sprintf("[%d] %s <%s>\n", i, user.Name, email))
	}

	fmt.Fprintln(out, "found users:\n"+strings.Join(foundUsers, ""))
	fmt.Fprintln(out, "Total unique browsers", uniqueBrowsers)

}
