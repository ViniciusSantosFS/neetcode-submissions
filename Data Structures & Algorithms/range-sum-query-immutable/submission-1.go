type NumArray struct {
    Prefix []int
}


/*
Run time O(n)
Space O(n)
*/
func Constructor(nums []int) NumArray {
    prefix := []int{0}
	for _, num := range nums {
		prefix = append(prefix, prefix[len(prefix) -1]+ num)
	}
	return NumArray{Prefix: prefix}
}

/*
Run time O(1)
Space O(1)
*/
func (this *NumArray) SumRange(left int, right int) int {
    return this.Prefix[right + 1] - this.Prefix[left]
}


/**
 * Your NumArray object will be instantiated and called as such:
 * obj := Constructor(nums);
 * param_1 := obj.SumRange(left,right);
 */