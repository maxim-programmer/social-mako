import sys
sys.setrecursionlimit(5000)
def count_spaces_iterative(text):
    count = 0
    for char in text:
        if char == " ":
            count += 1
    return count

def count_spaces_recursive(text):
    if not text:
        return 0
    
    current_char_count = 1 if text[0] == " " else 0
    return current_char_count + count_spaces_recursive(text[1:])

try:
    with open("input.txt", "r", encoding="utf-8") as f:
        content = f.read()
    
    print("Результаты подсчета:")
    print(f"Цикл: {count_spaces_iterative(content)}")
    print(f"Рекурсия: {count_spaces_recursive(content)}")

except FileNotFoundError:
    print("Файл input.txt не найден")