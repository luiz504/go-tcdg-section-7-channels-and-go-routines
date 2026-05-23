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

func checkLink(link string) {
	fmt.Println("Started Check for 👀👀👀", link)
	time.Sleep(1 * time.Second)
	_, err := http.Get(link)
	if err != nil {
		fmt.Println(err)
		fmt.Println(link, "might be down 😭")
		return
	}
	fmt.Println(link, "is up ✅")
}

func checkLinkWithChannel(link string, c chan string) {
	fmt.Println("Started Check for 👀👀👀", link)
	time.Sleep(1 * time.Second)

	_, err := http.Get(link)
	if err != nil {
		c <- link + " might be down 😭"
		return
	}

	c <- link + " is up ✅"
}

func checkLinkWithChannelMessage(link string, c chan Message) {
	fmt.Println("Started Check for 👀👀👀", link)
	time.Sleep(1 * time.Second)

	_, err := http.Get(link)
	if err != nil {
		c <- Message{Link: link, Status: "might be down 😭"}
		return
	}

	c <- Message{Link: link, Status: "is up ✅"}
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

	// //Concurrent execution => run `checkLink` function concurrently
	// for _, link := range links {
	// 	go checkLinkWithChannel(link, c)
	// 	// fmt.Println(<-c)
	// }
	// //Dummy way to wait for the goroutines to finish
	// for range links {
	// 	fmt.Println(<-c)
	// }

	mc := make(chan Message)

	for _, link := range links {
		go checkLinkWithChannelMessage(link, mc)
	}

	for {
		fmt.Println("👀👀👀 Checking for the links 👀👀👀")
		message := <-mc
		fmt.Println(message.Link)
		go checkLinkWithChannelMessage(message.Link, mc)
	}

}
