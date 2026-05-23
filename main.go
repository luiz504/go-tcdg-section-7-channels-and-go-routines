package main

import (
	"fmt"
	"net/http"
	"time"
)

type Message struct {
	Link   string
	Status string
}

func checkLinkWithChannel(link string, c chan string) {
	_, err := http.Get(link)
	if err != nil {
		fmt.Println(link, "might be down 😭")
		c <- link
		return
	}
	fmt.Println(link, "is up ✅")
	c <- link
}

func checkLinkWithChannelMessage(link string, c chan Message) {
	_, err := http.Get(link)
	if err != nil {
		m := Message{Link: link, Status: "might be down 😭"}
		fmt.Println("Link", m.Link, "| Status:", m.Status)

		c <- m
		return
	}
	m := Message{Link: link, Status: "is up ✅"}
	fmt.Println("Link", m.Link, "| Status:", m.Status)
	c <- m
}

func main() {
	links := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.amazon222.com",
		"https://www.youtube.com",
		"https://www.reddit.com",
		"https://www.twitter.com",
		"https://www.github.com",
		"https://www.linkedin.com",
	}

	//Sequential execution => wait till finished `checkLink` function then continue the loop
	// for _, link := range links {
	// 	checkLink(link)
	// }

	// c := make(chan string)

	// // //Concurrent execution => run `checkLink` function concurrently
	// for _, link := range links {
	// 	go checkLinkWithChannel(link, c)
	// }

	// for l := range c {
	// 	go func() {
	// 		time.Sleep(5 * time.Second)
	// 		checkLinkWithChannel(l, c)
	// 	}()
	// }

	mc := make(chan Message)

	for _, link := range links {
		go checkLinkWithChannelMessage(link, mc)
	}

	for m := range mc {
		go func(msg Message) {
			time.Sleep(5 * time.Second)
			checkLinkWithChannelMessage(msg.Link, mc)
		}(m)
	}

}
