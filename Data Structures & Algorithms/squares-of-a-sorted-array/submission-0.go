/*
Run time O(n)
Space O(n)
*/
func sortedSquares(nums []int) []int {
	posNums := []int{}
	negNums := []int{}
	res := []int{}
	
	for _, num := range nums {
		if (num >= 0) {
			posNums = append(posNums, num)
		} else {
			negNums = append(negNums, num)
		}
	}

	l := 0
	r := len(negNums) -1

	for l < len(posNums) && r >= 0 {
		squaredNeg := negNums[r] * negNums[r]
		squaredPos := posNums[l] * posNums[l]
		if squaredPos < squaredNeg {
			res = append(res, squaredPos)
			l++
		} else {
			res = append(res, squaredNeg)
			r--
		}
	}

	for r >= 0 {
		res = append(res, negNums[r] * negNums[r])
		r--
	}

	for l < len(posNums) {
		res = append(res, posNums[l] * posNums[l])
		l++
	}

	return res
}
