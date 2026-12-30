func moveZeroes(nums []int)  {


    count := 0

	for i, num := range nums {

		if num == 0 {
			count++
			continue
		}

		nums[i], nums[i-count] = nums[i-count], nums[i]
	}

    
    
}