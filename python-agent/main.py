import os
import json
import re
import requests
import time
import sys
from datetime import datetime
from dotenv import load_dotenv
from ollama import Client

# UI библиотеки
from rich.console import Console
from rich.panel import Panel
from rich.table import Table
from rich.align import Align
from rich.markdown import Markdown
from rich.prompt import Prompt, IntPrompt

# Настройка системного окружения
sys.stdout.reconfigure(encoding='utf-8')
console = Console()
load_dotenv(dotenv_path="../.env")

# --- КОНСТАНТЫ ---
WEATHER_RU = {"Clear": "Ясно ☀️", "Rain": "Дождь 🌧️", "Snow": "Снег ❄️"}
BENCHMARK_DIR = "../benchmark"
DEFAULT_POINTS_FILE = "points.json"

class LogisticsService:
    """Класс для работы с внешними сервисами: Погода, Go-оптимизатор и Ollama LLM."""

    def __init__(self):
        host = os.getenv("OLLAMA_HOST", "http://localhost:11434")
        self.client = Client(host=host)
        self.go_url = os.getenv("OPTIMIZER_URL", "http://localhost:8080")

    def get_weather(self, city: str = "Moscow") -> dict:
        """Получает текущую погоду через Open-Meteo API."""
        url = "https://api.open-meteo.com/v1/forecast?latitude=55.75&longitude=37.61&current_weather=true"
        try:
            r = requests.get(url, timeout=5).json()
            code = r['current_weather']['weathercode']
            weather_en = "Rain" if 51 <= code <= 67 else "Snow" if 71 <= code <= 86 else "Clear"
            return {
                "en": weather_en,
                "ru": WEATHER_RU.get(weather_en, "Ясно"),
                "temp": r['current_weather']['temperature']
            }
        except Exception:
            return {"en": "Clear", "ru": "Ясно", "temp": 15}

    def optimize_route(self, points: list, weather_en: str) -> dict:
        """Отправляет запрос к Go-микросервису для оптимизации маршрута."""
        payload = {
            "locations": points,
            "weather": weather_en,
            "hour": datetime.now().hour,
            "day_of_week": datetime.now().isoweekday()
        }
        resp = requests.post(f"{self.go_url}/api/v1/optimize/async", json=payload, timeout=30)
        resp.raise_for_status()
        return resp.json()

    def generate_report(self, weather_ru: str, result_data: dict) -> str:
        """Использует LLM для генерации аналитического отчета."""
        prompt = f"""
        Напиши профессиональный отчет логиста.
        Данные:
        - Погода: {weather_ru}.
        - Маршрут: {' -> '.join(result_data['route'])}.
        - Время расчета Go-алгоритмом: {result_data.get('execution_time', 'N/A')}.
        - Прогноз времени в пути: {result_data.get('total_time_h', 0):.2f} ч.
        Стиль: Строгий, деловой.
        """
        response = self.client.chat(model='gemma4:e2b', messages=[{'role': 'user', 'content': prompt}])
        return response['message']['content']


class LogisticsApp:
    """Основной класс приложения для управления состоянием и CLI."""

    def __init__(self):
        self.service = LogisticsService()
        self.points = []
        self.last_optimized_route = []

    def save_log(self, step: str, data: dict):
        """Сохраняет технические логи сессии в JSON."""
        os.makedirs("logs", exist_ok=True)
        filename = f"logs/session_{datetime.now().strftime('%Y%m%d')}.json"
        entry = {"timestamp": str(datetime.now()), "step": step, "data": data}
        with open(filename, "a", encoding="utf-8") as f:
            f.write(json.dumps(entry, ensure_ascii=False) + "\n")

    def manage_points(self, action: str):
        """Обработка действий со списком точек (добавление, удаление, вывод)."""
        if action == "add":
            name = Prompt.ask("Название точки")
            lat = float(Prompt.ask("Широта (lat)", default="55.75"))
            lon = float(Prompt.ask("Долгота (lon)", default="37.61"))
            self.points.append({"id": str(len(self.points)), "name": name, "lat": lat, "lon": lon})
            console.print(f"[green]✔ Точка '{name}' добавлена.[/green]")
        
        elif action == "remove":
            if not self.points: return
            self.show_points()
            idx = IntPrompt.ask("Номер для удаления", choices=[str(i) for i in range(len(self.points))])
            removed = self.points.pop(idx)
            console.print(f"[yellow]✔ Точка '{removed['name']}' удалена.[/yellow]")
            
        elif action == "show":
            if not self.points:
                console.print("[italic grey]Список пуст.[/italic grey]")
                return
            table = Table(title="Текущие точки")
            table.add_column("№"); table.add_column("Название"); table.add_column("Координаты")
            for i, p in enumerate(self.points):
                table.add_row(str(i), p['name'], f"{p['lat']}, {p['lon']}")
            console.print(table)

    def file_io(self, action: str):
        """Загрузка и сохранение данных в файлы."""
        if action == "save":
            data = self.last_optimized_route if self.last_optimized_route else self.points
            with open(DEFAULT_POINTS_FILE, "w", encoding="utf-8") as f:
                json.dump(data, f, ensure_ascii=False, indent=2)
            console.print(f"[green]✔ Сохранено в {DEFAULT_POINTS_FILE}[/green]")
        
        elif action == "load":
            if not os.path.exists(DEFAULT_POINTS_FILE): return
            with open(DEFAULT_POINTS_FILE, "r", encoding="utf-8") as f:
                self.points = json.load(f)
            console.print(f"[green]✔ Загружено {len(self.points)} точек.[/green]")

    def run_calculation(self, benchmark_file: str = None):
        """Запускает процесс оптимизации маршрута."""
        if benchmark_file:
            path = f"{BENCHMARK_DIR}/{benchmark_file}"
            if not os.path.exists(path):
                console.print(f"[red]Ошибка: {path} не найден[/red]")
                return
            with open(path, "r") as f: self.points = json.load(f)

        if len(self.points) < 2:
            console.print("[red]Нужно минимум 2 точки![/red]")
            return

        with console.status("[bold green]Связь с ИИ и Go-бэкендом..."):
            weather = self.service.get_weather()
            res = self.service.optimize_route(self.points, weather['en'])
            
            # Сортировка точек согласно ответу
            ordered = []
            for name in res['route']:
                for p in self.points:
                    if p['name'] == name:
                        ordered.append(p); break
            
            self.points = ordered
            self.last_optimized_route = ordered
            report = self.service.generate_report(weather['ru'], res)
            self.save_log("calculation", {"weather": weather, "exec_time": res['execution_time']})
            
        console.print(Panel(Markdown(report), title="[bold green]Финальный отчет[/bold green]"))

    def main_loop(self):
        """Главный цикл интерфейса."""
        console.clear()
        console.print(Panel(Align.center("[bold cyan]AI LOGISTICS TERMINAL v4.0[/bold cyan]")))
        
        menu = {
            "1": ("Показать список", lambda: self.manage_points("show")),
            "2": ("Добавить точку", lambda: self.manage_points("add")),
            "3": ("Удалить точку", lambda: self.manage_points("remove")),
            "4": ("Рассчитать маршрут", self.run_calculation),
            "5": ("Загрузить (points.json)", lambda: self.file_io("load")),
            "6": ("Сохранить (points.json)", lambda: self.file_io("save")),
            "7": ("Easy Benchmark", lambda: self.run_calculation("easy_example.json")),
            "8": ("Stress Test (30 pts)", lambda: self.run_calculation("hard_example.json")),
            "0": ("Выход", sys.exit)
        }

        while True:
            console.print("\n[bold]Меню:[/bold]")
            for k, v in menu.items(): console.print(f"{k}. {v[0]}")
            
            choice = Prompt.ask("\nДействие", choices=list(menu.keys()))
            menu[choice][1]()

if __name__ == "__main__":
    if os.getenv("DOCKER_MODE"): time.sleep(5)
    app = LogisticsApp()
    app.main_loop()