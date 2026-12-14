package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Item interface
type Item interface {
 ID() string
 Title() string
 LoanDays() int
}

// Book structure
type Book struct {
 id     string
 title  string
 author string
 pages  int
}

// Magazine structure
type Magazine struct {
 id    string
 title string
 issue int
}

// DVD structure
type DVD struct {
 id      string
 title   string
 minutes int
}

// Book methods
func (b Book) ID() string {
 return b.id
}

func (b Book) Title() string {
 return b.title
}

func (b Book) LoanDays() int {
 return 21
}

func (b Book) String() string {
 return fmt.Sprintf("Book %s %q", b.id, b.title)
}

// Magazine methods
func (m Magazine) ID() string {
 return m.id
}

func (m Magazine) Title() string {
 return m.title
}

func (m Magazine) LoanDays() int {
 return 7
}

func (m Magazine) String() string {
 return fmt.Sprintf("Magazine %s %q", m.id, m.title)
}

// DVD methods
func (d DVD) ID() string {
 return d.id
}

func (d DVD) Title() string {
 return d.title
}

func (d DVD) LoanDays() int {
 return 3
}

func (d DVD) String() string {
 return fmt.Sprintf("DVD %s %q", d.id, d.title)
}

// ByTitle implements sort.Interface
type ByTitle []Item

func (b ByTitle) Len() int {
 return len(b)
}

func (b ByTitle) Less(i, j int) bool {
 return strings.ToLower(b[i].Title()) <
  strings.ToLower(b[j].Title())
}

func (b ByTitle) Swap(i, j int) {
 b[i], b[j] = b[j], b[i]
}

// DueDate calculates the due date
func DueDate(it Item, borrowed time.Time) time.Time {
 return borrowed.AddDate(0, 0, it.LoanDays())
}

// Describe uses a type switch
func Describe(it Item) string {
 switch v := it.(type) {
 case Book:
  return fmt.Sprintf("by %s, %d pages",
   v.author, v.pages)

 case Magazine:
  return fmt.Sprintf("issue %d", v.issue)

 case DVD:
  return fmt.Sprintf("%d min", v.minutes)

 default:
  return "Unknown item"
 }
}

func main() {
 // Five items in one []Item
 items := []Item{
  Magazine{
   id:    "M-3",
   title: "Algorithms Today",
   issue: 7,
  },
  Magazine{
   id:    "M-7",
   title: "Go Monthly",
   issue: 42,
  },
  DVD{
   id:      "D-1",
   title:   "Gophers in Space",
   minutes: 95,
  },
  Book{
   id:     "B-1",
   title:  "The Gopher's Handbook",
   author: "A. Gopher",
   pages:  352,
  },
  Book{
   id:     "B-2",
   title:  "Web Apps with Go",
   author: "D. Coder",
   pages:  280,
  },
 }

 // Sort by title
 sort.Sort(ByTitle(items))

 // Borrowing date
 borrowed := time.Date(
  2026, time.September, 1,
  0, 0, 0, 0, time.UTC,
 )

 // Print catalog
 for _, item := range items {
  fmt.Printf(
   "%-4s %-28s %-30s due %s\n",
   item.ID(),
   item.Title(),
   Describe(item),
   DueDate(item, borrowed).Format("02 Jan 2006"),
  )
 }

 // Demonstrate fmt.Stringer
 fmt.Println(items[0])
 fmt.Println(items[2])
}