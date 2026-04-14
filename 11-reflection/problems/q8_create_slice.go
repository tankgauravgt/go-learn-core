package problems

import "reflect"

func CreateSlice() {
    // Create a []int with length 5
    sliceType := reflect.SliceOf(reflect.TypeOf(0))
    slice := reflect.MakeSlice(sliceType, 5, 5)
    
    // Set values
    for i := 0; i < 5; i++ {
        slice.Index(i).SetInt(int64(i * 2))
    }
    
    // Convert to []int
    result := slice.Interface().([]int)
    _ = result // [0, 2, 4, 6, 8]
}
