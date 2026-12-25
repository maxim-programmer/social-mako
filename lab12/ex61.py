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
def expensive_computation(x):
    print(f"Вычисление для {x}...")
    return x * x

print(expensive_computation(4))
print(expensive_computation(4))