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

## Qt Quick 3D в сборке

В Veyra 2.2.5 есть Qt 6.8.3, но без Qt Quick 3D. CI ставит модули `qtquick3d`
и `qtshadertools` той же версии и кладёт в `app/` модули QML `QtQuick3D` и
`QtQuick3D.Helpers` с нужными DLL (`studio/stage_quick3d.py` находит их по
импортам через dumpbin). `verify_runtime.py` проверяет, что модель PS5
компилируется в упакованной программе.

Если 3D не загрузился (нет модуля, программный рендер Qt), экран сам
показывает прежние плоские картинки геймпадов.
