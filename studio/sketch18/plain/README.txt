Наброски «Плеер» (8, экраны a1-a4) и «Панель» (9, экраны b1-b4).

1. Кадры игр: python (с модулем bpy) land.py city|forest|peak fr/ИМЯ.png 1280 36   (по 3-5 минут каждый, лучше в фоне)
   forest: convert -modulate 97,150 -sigmoidal-contrast 3x50%
   peak:   convert -color-matrix '0.86 0.05 0.02  0.04 0.90 0.08  0.04 0.10 1.14' -modulate 104,120 -sigmoidal-contrast 3.5x42%
2. node shot.cjs $PWD/p.html a1 a2 a3 a4 b1 b2 b3 b4 -> S_*.png
3. node bshot.cjs -> 8-pleer.jpg, 9-panel.jpg
