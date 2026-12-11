package reverse

func Reverse(input string) string {
    s := []rune(input)

    st, end := 0, len(s)-1
    for st < end {
        s[st], s[end] = s[end], s[st]
        st++
        end--
    }

    return string(s)
}
