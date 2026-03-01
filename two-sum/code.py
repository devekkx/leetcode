from typing import List

class Solution:
    def twoSum(self, nums: List[int], target: int) -> List[int]:
        exists = {}
        
        for i, n in enumerate(nums):
            if target - n in exists:
                return [exists[target - n], i]
            exists[n] = i
        return None