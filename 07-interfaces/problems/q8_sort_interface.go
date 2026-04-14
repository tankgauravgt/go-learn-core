package problems

import "sort"

// IntSlice - type that implements sort.Interface
type IntSlice []int

func (s IntSlice) Len() int           { return len(s) }
func (s IntSlice) Less(i, j int) bool { return s[i] < s[j] }
func (s IntSlice) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

// SortDemo demonstrates custom sort
func SortDemo() {
    s := IntSlice{5, 2, 8, 1, 9}
    sort.Sort(s)
    _ = s // [1 2 5 8 9]
}
