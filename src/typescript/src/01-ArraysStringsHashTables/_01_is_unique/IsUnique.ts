export class IsUnique {
  private static NUMBER_OF_CHARS = 128;

  public static isUnique(s: string) {
    if (s.length > this.NUMBER_OF_CHARS) return false;
    return new Set(s).size === s.length;
  }
}
