from decimal import Decimal, getcontext
from fractions import Fraction

prices = [19.99, 5.49, 3.50, 12.30, 49.64, 31.01, 7.99]

getcontext().prec = 28

total_float = sum(prices)
discounted_float = total_float * 0.93
with_nds_float = discounted_float * 1.20
part_float = with_nds_float / 3

prices_dec = [Decimal(str(p)) for p in prices]
total_dec = sum(prices_dec)
discounted_dec = total_dec * Decimal('0.93')
with_nds_dec = discounted_dec * Decimal('1.20')
part_dec = with_nds_dec / Decimal('3')

prices_frac = [Fraction(str(p)) for p in prices]
total_frac = sum(prices_frac)
discounted_frac = total_frac * Fraction(93, 100)
with_nds_frac = discounted_frac * Fraction(120, 100)
part_frac = with_nds_frac / 3

print(f"Тип данных | Итоговая сумма | Одна треть")
print(f"float | {with_nds_float} | {part_float}")
print(f"Decimal | {with_nds_dec} | {part_dec}")
print(f"Fraction | {with_nds_frac} | {part_frac}")
print(f"Fraction(float) | {float(with_nds_frac)} | {float(part_frac)}")
