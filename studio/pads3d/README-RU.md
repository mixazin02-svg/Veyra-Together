# 3D-геймпады (11.5)

Модели для экрана «Проверка геймпада» и главного экрана (`together/Pad3D.qml`).
Это собственные упрощённые формы, построенные из функций расстояния (SDF):
никаких сканов, чужих 3D-файлов и логотипов производителей. Кнопка «домой»
показана нейтральным кольцом.

| Файл | Что делает |
| --- | --- |
| `sdf.py` | примитивы: скруглённые коробки, эллипсоиды, капсулы, 2D-фигуры для значков |
| `mesh.py` | marching cubes → упрощение (pyfqmr) → нормали → компактная запись |
| `make_pads3d.py` | сами модели: `ps5`, `ps4`, `series` (Series/One/360), `switch` |
| `make_shadow.py` | мягкая тень карточек `together/shadow.png` |

Результат лежит в `studio/qml/Veyra/together/pad3d/`: `<модель>.js` (вершины,
нормали и индексы в base64-подобном виде, по частям: корпус, кнопки, стики,
курки), `Pad_<модель>.qml`, общий `PadParts.qml`, `decode.js` и студийный свет
`studio.hdr`. Каждая модель грузится только когда нужна.

## Пересобрать

```
python -m venv venv && venv/bin/pip install numpy scikit-image scipy pyfqmr Pillow
cd studio/pads3d
../../venv/bin/python make_pads3d.py            # все модели, ~1 минута
../../venv/bin/python make_pads3d.py ps5 switch # только эти
../../venv/bin/python make_shadow.py
```

## Свои модели из CAD (11.5.1)

`cad_pads.py` превращает CAD-модель геймпада (STEP или IGES) в такую же
модель по частям, и её кнопки, стики, курки и крестовина двигаются от ввода.
Результат кладётся в папку `my-pads` рядом с Veyra.exe, а не в репозиторий:
CAD-модели с сайтов вроде GrabCAD обычно разрешены только для личного
использования.

```
venv/bin/pip install numpy pyfqmr cadquery-ocp
cd studio/pads3d
../../venv/bin/python cad_pads.py series "Controller Model v32.step" ПУТЬ/Veyra-Together/my-pads
../../venv/bin/python cad_pads.py ps4 playstation_com.STEP ПУТЬ/Veyra-Together/my-pads
../../venv/bin/python cad_pads.py ps5 "PS5 DUALSCENE CONTROLLER.STEP" ПУТЬ/Veyra-Together/my-pads
../../venv/bin/python cad_pads.py debug ФАЙЛ ПАПКА  # каждая деталь своим цветом, с номерами
```

Рецепты знают детали конкретных моделей. `series` — модель Xbox Series
с деталями по именам (A, B, X, Y, Joystick, Direction Button, R and L
Buttons…). `ps4` — модель DualShock 4, где кнопки срощены с корпусом: они
вырезаются по граням в известных местах. `ps5` — DualSense из SolidWorks:
71 деталь без имён, нарисована в 6 раз крупнее (рецепт уменьшает её до
160 мм); детали узнаются по месту, символы на кнопках и стрелки крестовины —
по своим граням, L1 и L2 (одна деталь) делятся по граням. Для другой модели нужен свой
рецепт: смотрите `debug` и пишите правила по именам или координатам.

Программа спрашивает VeyraLink (`{"op":"my-pads"}`, `mypads.go`), какие
модели лежат в my-pads, и грузит `Pad_<модель>.qml`. Если файл битый,
остаётся встроенная модель.

## Qt Quick 3D в сборке

В Veyra 2.2.5 есть Qt 6.8.3, но без Qt Quick 3D. CI ставит модули `qtquick3d`
и `qtshadertools` той же версии и кладёт в `app/` модули QML `QtQuick3D` и
`QtQuick3D.Helpers` с нужными DLL (`studio/stage_quick3d.py` находит их по
импортам через dumpbin). `verify_runtime.py` проверяет, что модель PS5
компилируется в упакованной программе.

Если 3D не загрузился (нет модуля, программный рендер Qt), экран сам
показывает прежние плоские картинки геймпадов.
