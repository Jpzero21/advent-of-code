package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err = f.Close(); err != nil {
			log.Fatal(err)
		}
	}()

	ids := make(map[string]int)

	s := bufio.NewScanner(f)
	for s.Scan() {
		ids[s.Text()]++
	}

	if err := s.Err(); err != nil {
		log.Fatal(err)
	}

	// i got this from a forum like a caveman
	// https://forum.golangbridge.org/t/sort-a-map-by-value/27710/2
	keys := make([]string, 0, len(ids))
	for key := range ids {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return ids[keys[i]] > ids[keys[j]] })
	// ---

	var (
		first        = asInt(keys[0])
		second       = asInt(keys[1])
		third        = asInt(keys[2])
		firstToLast  = asInt(keys[len(keys)-1])
		secondToLast = asInt(keys[len(keys)-2])
		thirdToLast  = asInt(keys[len(keys)-3])
	)
	fmt.Println("Most often:", first*second*third)
	fmt.Println("Least often:", firstToLast*secondToLast*thirdToLast)
}

func asInt(x string) int {
	i, err := strconv.ParseInt(x, 10, 64)
	if err != nil {
		log.Fatal(err)
	}
	return int(i)
}
