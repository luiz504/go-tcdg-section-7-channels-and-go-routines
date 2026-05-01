package main

import "fmt"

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
		fmt.Println(link)
	}
}
