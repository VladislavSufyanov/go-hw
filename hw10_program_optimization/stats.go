package hw10programoptimization

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/mailru/easyjson" //nolint:depguard
)

var userPool = NewTypedPool(func() *User {
	return &User{}
})

type DomainStat map[string]int

func GetDomainStat(r io.Reader, domain string) (DomainStat, error) {
	defer userPool.Put(userPool.Get())
	compiledRegex, err := regexp.Compile(fmt.Sprintf("\\.%s$", domain))
	if err != nil {
		return nil, err
	}
	result := make(DomainStat)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		user := userPool.Get()
		if err := easyjson.Unmarshal(scanner.Bytes(), user); err != nil {
			return nil, err
		}
		matched := compiledRegex.Match([]byte(user.Email))
		if matched {
			result[strings.ToLower(strings.SplitN(user.Email, "@", 2)[1])]++
		}
		userPool.Put(user)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
