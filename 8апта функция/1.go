package main

import "fmt"

// IsPrime функциясы санның жай (простое) не құрама екенін тексереді
func IsPrime(n int) bool {
    // 1 және 0 жай сан емес
    if n <= 1 {
        return false
    }

    // 2 — жай сан
    if n == 2 {
        return true
    }

    // Егер сан 2-ге бөлінсе — құрама
    if n%2 == 0 {
        return false
    }

    // 3-тен бастап √n-ге дейін тексереміз
    for i := 3; i*i <= n; i += 2 {
        if n%i == 0 {
            return false
        }
    }

    return true
}

func main() {
    var num int
    fmt.Print("Сан енгізіңіз: ")
    fmt.Scan(&num)

    if IsPrime(num) {
        fmt.Println(num, "— жай сан ✅")
    } else {
        fmt.Println(num, "— құрама сан ❌")
    }
}
