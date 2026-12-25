import math

def is_prime_recursive(n, divisor=None):
    if n < 2:
        return False
    
    if divisor is None:
        divisor = 2
        
    if divisor > math.sqrt(n):
        return True
    
    if n % divisor == 0:
        return False
    
    return is_prime_recursive(n, divisor + 1)

test_numbers = [2, 7, 10, 13, 25, 97]
for num in test_numbers:
    print(f"Число {num} простое? {is_prime_recursive(num)}")