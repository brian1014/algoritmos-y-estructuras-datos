class IsUnique:
    NUMBER_OF_CHARS = 128

    def is_unique(self, s: str) -> bool:
        if len(s) > self.NUMBER_OF_CHARS:
            return False

        return len(set(s)) == len(s)
