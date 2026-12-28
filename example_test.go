package libcache_test

import (
	"fmt"

	"github.com/shaj13/libcache"
	_ "github.com/shaj13/libcache/lru" // Register the LRU policy.
)

func ExampleReplacementPolicy_New() {
	cache := libcache.LRU.New(2)
	cache.Store("apple", 3)
	fmt.Println(cache.Load("apple"))
	cache.Delete("apple")
	fmt.Println(cache.Load("apple"))
	// Output:
	// 3 true
	// <nil> false
}

func ExampleCache_Peek() {
	cache := libcache.LRU.New(2)
	cache.Store("a", 1)
	cache.Store("b", 2)

	cache.Load("a")              // Make a the most recently used entry.
	fmt.Println(cache.Peek("b")) // Read b without changing the order.
	cache.Store("c", 3)          // Evict the least recently used entry.

	fmt.Println(cache.Contains("a"))
	fmt.Println(cache.Contains("b"))
	// Output:
	// 2 true
	// true
	// false
}
