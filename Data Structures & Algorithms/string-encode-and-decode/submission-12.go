type Solution struct{}

func (s *Solution) Encode(strs []string) string {
    var result string

    for _, str := range strs {
        result += strconv.Itoa(len(str)) + "%" + str
    }

    return result
}

func (s *Solution) Decode(encoded string) []string {
    var list []string

    for i := 0; i < len(encoded); {
        j := i
        for encoded[j] != '%' {
            j++
        }

        number, err := strconv.Atoi(encoded[i:j])
        if err != nil {
            return list
        }
        j++

        result := encoded[j : j+number]
        list = append(list, result)

        i = j + number
    }

    return list
}
