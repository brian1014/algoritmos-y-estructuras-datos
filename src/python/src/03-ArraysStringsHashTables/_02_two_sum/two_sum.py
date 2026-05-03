class TwoSum:
    @staticmethod
    def two_sum(nums: list[int], target: int):
        if len(nums) < 2:
            return None

        compDir = {}

        for index, value in enumerate(nums):
            if value in compDir:
                return [index, compDir.get(value)]

            complement = target - value
            compDir[complement] = index

        return None
