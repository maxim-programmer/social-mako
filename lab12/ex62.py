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
def count_paths(m, n):
    if m == 1 or n == 1:
        return 1
    
    return count_paths(m - 1, n) + count_paths(m, n - 1)

m, n = 3, 3
print(f"Количество путей для сетки {m}x{n}: {count_paths(m, n)}")

print(f"Количество путей для сетки 15x15: {count_paths(15, 15)}")