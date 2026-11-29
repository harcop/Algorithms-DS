package leetcode

// LeetCode #714 - Best Time to Buy and Sell Stock with Transaction Fee
//
// LeetCode names this maxProfit; that name already belongs to the single-sale version (#121).
// Cash is the profit after a sale, and holding is the profit after a buy, with the fee taken when selling.
func maxProfitWithFee(prices []int, fee int) int {
	cash, hold := 0, -prices[0]
	for i := 1; i < len(prices); i++ {
		cash = max(cash, hold+prices[i]-fee)
		hold = max(hold, cash-prices[i])
	}
	return cash
}
