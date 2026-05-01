package main

import (
	"fmt"
	"net/http"
)

func checkLink(link string) {
	_, err := http.Get(link)
	if err != nil {
		fmt.Println(err)
		fmt.Println(link, "might be down 😭")
		return
	}
	fmt.Println(link, "is up ✅")
}

func main() {
	links := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.amazon.com",
		"https://www.youtube.com",
		"https://www.reddit.com",
		"https://www.twitter.com",
		"https://www.github.com",
		"https://www.linkedin.com",
	}

	for _, link := range links {
		checkLink(link)
	}
}
