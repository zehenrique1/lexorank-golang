# LexoRank - Go Implementation

![Go Version](https://img.shields.io/badge/Go-1.24.4+-blue.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)

A Go implementation of the LexoRank algorithm for efficiently ordering items in sortable lists. LexoRank allows for dynamic insertion of items at any position without requiring renumbering of existing items.

## 📋 Table of Contents

- [What is LexoRank?](#what-is-lexorank)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [API Reference](#api-reference)
- [Examples](#examples)
- [Use Cases](#use-cases)
- [Contributing](#contributing)

## 🤔 What is LexoRank?

LexoRank is a ranking system that solves the problem of efficiently inserting items at any position in an ordered list. Traditional numbering systems (1, 2, 3, 4...) require renumbering many items when inserting between existing positions. LexoRank uses a bucket and position system that allows infinite insertion points.

### Format: `bucket|position`

- **bucket**: String identifier for logical grouping (e.g., "0", "1", "A")
- **position**: Base62-encoded string representing the position within the bucket

## 🚀 Installation

```bash
go mod init your-project
# Copy the lexorank package to your project
```

## ⚡ Quick Start

```go
package main

import (
    "fmt"
    "your-project/lexorank"
)

func main() {
    // Create the first rank in bucket "0"
    first := lexorank.FirstRank("0")
    fmt.Println("First rank:", first) // Output: 0|0

    // Get the next rank
    next, _ := lexorank.NextRank(first)
    fmt.Println("Next rank:", next) // Output: 0|1

    // Create a rank between two existing ranks
    between, _ := lexorank.BetweenRanks(first, next)
    fmt.Println("Between rank:", between) // Output: 0|G (middle point)
}
```

## 📚 API Reference

### Core Functions

#### `FirstRank(bucket string) string`

Creates the first rank in the specified bucket.

**Parameters:**
- `bucket` - The bucket identifier as a string

**Returns:**
- String representation of the first rank in format "bucket|0"

**Example:**
```go
rank := lexorank.FirstRank("0")
// Result: "0|0"
```

#### `NextRank(rank string) (string, error)`

Generates the next rank after the given rank.

**Parameters:**
- `rank` - The current rank in "bucket|position" format

**Returns:**
- The next rank as a string, or an error if the rank format is invalid

**Example:**
```go
next, err := lexorank.NextRank("0|5")
if err != nil {
    log.Fatal(err)
}
// Result: "0|6"
```

#### `PrevRank(rank string) (string, error)`

Generates the previous rank before the given rank.

**Parameters:**
- `rank` - The current rank in "bucket|position" format

**Returns:**
- The previous rank as a string, or an error if the rank format is invalid

**Example:**
```go
prev, err := lexorank.PrevRank("0|5")
if err != nil {
    log.Fatal(err)
}
// Result: "0|4"
```

#### `BetweenRanks(first, second string) (string, error)`

Generates a rank that sorts between two given ranks. This is the core function for inserting items at any position.

**Parameters:**
- `first` - The first rank in "bucket|position" format (can be empty)
- `second` - The second rank in "bucket|position" format (can be empty)

**Returns:**
- A rank that sorts between the two input ranks, or an error if invalid

**Example:**
```go
between, err := lexorank.BetweenRanks("0|A", "0|C")
if err != nil {
    log.Fatal(err)
}
// Result: "0|B" (or a calculated middle point)
```

## 💡 Examples

### Example 1: Building a Task List

```go
package main

import (
    "fmt"
    "your-project/lexorank"
)

type Task struct {
    ID   int
    Name string
    Rank string
}

func main() {
    var tasks []Task
    
    // Create first task
    firstRank := lexorank.FirstRank("0")
    tasks = append(tasks, Task{1, "Setup project", firstRank})
    
    // Add task at the end
    nextRank, _ := lexorank.NextRank(firstRank)
    tasks = append(tasks, Task{2, "Write code", nextRank})
    
    // Insert task between existing tasks
    betweenRank, _ := lexorank.BetweenRanks(firstRank, nextRank)
    tasks = append(tasks, Task{3, "Plan architecture", betweenRank})
    
    // Sort tasks by rank
    lexorank.SortLexoRanksStruct(tasks)
    
    fmt.Println("Tasks in order:")
    for _, task := range tasks {
        fmt.Printf("- %s (Rank: %s)\n", task.Name, task.Rank)
    }
    
    // Output:
    // - Setup project (Rank: 0|0)
    // - Plan architecture (Rank: 0|G)
    // - Write code (Rank: 0|1)
}
```

### Example 2: Working with Different Buckets

```go
func main() {
    // Create ranks in different buckets
    todoRank := lexorank.FirstRank("TODO")
    inProgressRank := lexorank.FirstRank("PROGRESS")
    doneRank := lexorank.FirstRank("DONE")
    
    fmt.Println("TODO:", todoRank)         // TODO|0
    fmt.Println("IN PROGRESS:", inProgressRank) // PROGRESS|0
    fmt.Println("DONE:", doneRank)         // DONE|0
    
    // Add more items to TODO bucket
    todo2, _ := lexorank.NextRank(todoRank)
    todo3, _ := lexorank.NextRank(todo2)
    
    fmt.Println("Second TODO:", todo2)     // TODO|1
    fmt.Println("Third TODO:", todo3)      // TODO|2
    
    // Insert between first and second TODO
    betweenTodos, _ := lexorank.BetweenRanks(todoRank, todo2)
    fmt.Println("Between TODOs:", betweenTodos) // TODO|G
}
```

### Example 3: Dynamic Insertion

```go
func main() {
    ranks := []string{
        lexorank.FirstRank("0"),  // 0|0
    }
    
    // Add 5 more ranks
    for i := 0; i < 5; i++ {
        next, _ := lexorank.NextRank(ranks[len(ranks)-1])
        ranks = append(ranks, next)
    }
    
    fmt.Println("Initial ranks:", ranks)
    // [0|0, 0|1, 0|2, 0|3, 0|4, 0|5]
    
    // Insert between first and second
    between, _ := lexorank.BetweenRanks(ranks[0], ranks[1])
    fmt.Println("Inserted between 0 and 1:", between) // 0|G
    
    // Insert between the new rank and second
    between2, _ := lexorank.BetweenRanks(between, ranks[1])
    fmt.Println("Inserted again:", between2) // 0|S
}
```

## 🎯 Use Cases

### Perfect for:
- **Task Management Systems** - Kanban boards, todo lists
- **Content Management** - Article ordering, menu items
- **Database Records** - Any sortable list that needs dynamic reordering
- **UI Components** - Drag-and-drop lists, priority queues
- **Gaming** - Leaderboards, item inventories

### Advantages:
- ✅ **Efficient Insertion** - No need to renumber existing items
- ✅ **Infinite Positions** - Can always insert between any two ranks
- ✅ **Sortable** - Natural string sorting works correctly
- ✅ **Compact** - Base62 encoding keeps strings short
- ✅ **Bucket Support** - Logical grouping with separate ordering

## 🏃‍♂️ Running the Example

```bash
# Clone or download the project
cd golang

# Run the example application
go run main.go
```

Expected output:
```
LexoRank Example Application
---------------------------
0|0
0|B <nil>
0|C <nil>
0|B <nil>
0|Y <nil>
0|AC <nil>
```

## 🔧 Sorting Functions

The package also provides sorting utilities:

```go
// Sort slice of maps
items := []map[string]interface{}{
    {"name": "Task 1", "rank": "0|B"},
    {"name": "Task 2", "rank": "0|A"},
}
lexorank.SortLexoRanksMap(items, "rank")

// Sort slice of structs
tasks := []lexorank.Item{
    {ID: 1, Name: "Second", RankOrder: "0|B"},
    {ID: 2, Name: "First", RankOrder: "0|A"},
}
lexorank.SortLexoRanksStruct(tasks)
```

## 🤝 Contributing

1. Fork the project
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Inspired by Atlassian's LexoRank algorithm
- Built with Go's excellent standard library
- Thanks to the open-source community

---

**Made with ❤️ in Go**
