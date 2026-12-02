func isPalindrome(s string) bool {
    s = strings.ToLower(s)

    cleaned := ""

    for _, char := range s {
        if unicode.IsLetter(char) || unicode.IsDigit(char) {
            cleaned += string(char)
        }
    }

    for i := 0; i < len(cleaned)/2; i++ {
        if cleaned[i] != cleaned[len(cleaned)-1-i] {
            return false
        }
    }

    return true
}