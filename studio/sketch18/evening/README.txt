Набросок «Вечер вдвоём» (вариант 7).

1. Рядом нужны кадры игр sands.png, sea.png, north.png, lake.png: node studio/scenes/draw.cjs ПАПКА
2. mkdir -p bk site/i; for n in petya lena sasha kostya; do node bake.cjs $n & done; wait
3. python3 pack.py   (нужен Pillow; кладёт картинки в site/i)
4. cp index.html site/ и открыть site/index.html. Снимки всех экранов: node play.cjs

scene.js рисует комнату, диван и людей; слои отдельно: bg, people, sofa.
