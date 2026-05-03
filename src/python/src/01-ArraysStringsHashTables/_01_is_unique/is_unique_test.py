# test_is_unique.py
from is_unique import IsUnique


class TestIsUnique:
    def test_should_return_true_if_is_unique(self):
        solution = IsUnique()

        assert solution.is_unique("abcde") is True
        assert solution.is_unique("aAbBcCdDeE") is True
        assert solution.is_unique("abcded") is False
