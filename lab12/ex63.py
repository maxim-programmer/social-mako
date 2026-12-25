import random

def memoize(func):
    cache = {}
    def wrapper(*args):
        if args in cache:
            return cache[args]
        result = func(*args)
        cache[args] = result
        return result
    return wrapper

@memoize
def multiply_random(n):
    if n <= 0:
        return 1
    coeff = random.uniform(1, 10)
    print(f"Генерация случайного числа для n={n}...")
    return coeff * multiply_random(n - 1)

print(f"Результат 1: {multiply_random(5)}")
print(f"Результат 2: {multiply_random(5)}")