export class TwoSum {
  public static twoSum(nums: number[], target: number) {
    if (nums.length < 2) return null;

    const compMap = new Map<number, number>();

    for (let index = 0; index < nums.length; index++) {
      const value = nums[index]!;
      if (compMap.has(value)) return [index, compMap.get(value)!];

      const complement = target - value;

      compMap.set(complement, index);
    }

    return null;
  }
}
