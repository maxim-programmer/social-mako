import time
import sys

def factorial_iterative(n):
    result = 1
    for i in range(2, n + 1):
        result *= i
    return result

def factorial_recursive(n):
    if n <= 1:
        return 1
    return n * factorial_recursive(n - 1)

def benchmark():
    test_values = [10, 50, 100, 500]
    print("n | Цикл (сек) | Рекурсия (сек)")
    
    for n in test_values:
        start = time.perf_counter()
        factorial_iterative(n)
        end_iter = time.perf_counter() - start
        
        start = time.perf_counter()
        factorial_recursive(n)
        end_rec = time.perf_counter() - start
        
        print(f"{n} | {end_iter:.8f} | {end_rec:.8f}")

benchmark()

n_large = 1000

print(f"\nРасчет итеративно для n={n_large}:")
try:
    start = time.perf_counter()
    res = factorial_iterative(n_large)
    end = time.perf_counter() - start
    print(f"Выполнено за {end:.8f} сек")
except Exception as e:
    print(f"Ошибка: {e}")

print(f"\nРасчет рекурсивно для n={n_large}:")
try:
    start = time.perf_counter()
    res = factorial_recursive(n_large)
    end = time.perf_counter() - start
    print(f"Выполнено за {end:.8f} сек")
except RecursionError as e:
    print(f"Ошибка: {e}")