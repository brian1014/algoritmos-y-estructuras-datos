from two_sum import TwoSum


class TestTwoSum:
    def test_two_sum_is_ok(self):
        array = [9, 2, 5, 6]
        result = TwoSum.two_sum(array, 7)

        assert result is not None
        assert result[0] == 2
        assert result[1] == 1
        assert TwoSum.two_sum(array, 50) is None
