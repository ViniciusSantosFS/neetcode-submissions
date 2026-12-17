/*
Run time O(n)
Space O(1)
*/
func maxProfit(prices []int) int {
	profit := 0
	minPrice := prices[0]

	for _, price := range prices[1:] {
		profit = max(profit, price - minPrice)
		minPrice = min(minPrice, price)
	}

	return profit
}
