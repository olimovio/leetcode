func moveZeroes(nums []int)  {


    count := 0


     for i , num := range nums{
        if num != 0{
            nums[i] , nums[count] = nums[count] , nums[i]
            count++
        }
     }

    
    
}