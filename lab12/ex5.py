import time

def power_iterative(a, n):
    res = 1
    for _ in range(n):
        res *= a
    return res

def power_fast_recursive(a, n):
    if n == 0:
        return 1
    if n % 2 == 0:
        half = power_fast_recursive(a, n // 2)
        return half * half
    else:
        return a * power_fast_recursive(a, n - 1)

def benchmark():
    base = 2
    powers = [10, 100, 1000, 5000]
    print("Степень | Цикл (сек) | Быстрая рекурсия (сек)")
    
    for p in powers:
        start = time.perf_counter()
        power_iterative(base, p)
        t_iter = time.perf_counter() - start
        
        start = time.perf_counter()
        power_fast_recursive(base, p)
        t_rec = time.perf_counter() - start
        
        print(f"{p} | {t_iter:.8f} | {t_rec:.8f}")

benchmark()