"""Generate the static guest without embedding any native modules or credentials."""
from pathlib import Path
import sys, shutil
root = Path(__file__).resolve().parent
out = Path(sys.argv[1])
shutil.copytree(root/'source/web', out, dirs_exist_ok=True)
html = (out/'index.html').read_text().replace('<body>', '<body data-guest class="guest">').replace('<head>', '''<head>
    <meta name="referrer" content="no-referrer">
    <meta name="robots" content="noindex,nofollow">
    <meta http-equiv="Content-Security-Policy" content="default-src 'self'; connect-src 'self' wss://0.peerjs.com https://0.peerjs.com https://*.metered.live; media-src 'self' blob:; object-src 'none'; base-uri 'none'; form-action 'none'">''')
html=html.replace('2.2.5 · тестовая сборка','Гостевой режим').replace('Подключиться к другу','Играть с другом').replace('Введи шесть цифр или вставь приглашение VC3 из чата.', 'Введи шесть цифр от владельца или вставь приглашение. Если код уже заполнен, нажми «Подключиться».').replace('placeholder="Код или приглашение"','placeholder="Код комнаты"').replace('<article class="connection">','''<article class="how">
              <h2>Перед игрой</h2>
              <p>Подключи геймпад и нажми любую кнопку. Можно играть и с клавиатуры.</p>
              <p>После входа сравните число «Сверка» по голосу. Владелец отдельно разрешает показ и управление.</p>
              <p class="note">Вход по коду использует PeerJS. При прямой связи участники могут видеть сетевые адреса друг друга. Подключайся только к знакомым.</p>
            </article>
            <article class="connection">''')
html=html[:html.index('Автовыбор предпочитает SDL')]+'''Вибрация зависит от браузера и модели контроллера. Держи вкладку игры активной.
        </p>
      </details>
      <footer><a href="licenses.txt">Авторы и лицензии</a></footer>
    </main>
  </body>
</html>'''
(out/'index.html').write_text(html)
with (out/'style.css').open('a') as f:f.write("""
#settings nav, .connection h2, #hostSetup, #v2Setup {display:none!important}
#guestSetup {background:linear-gradient(115deg,#18352c,#17221f);border-color:#315247}
#guestSetup h2 {font-size:23px;margin:6px 0 15px}
#code {min-width:0;font:600 19px monospace;letter-spacing:.13em}
#code::placeholder {font:400 14px system-ui;letter-spacing:normal}
#guestSetup .row {margin-top:18px}
.how p {line-height:1.55}
footer {padding:18px 0;font-size:12px}
@media(max-width:540px){#guestSetup .row{display:grid;grid-template-columns:1fr}#code{width:100%}.brand small{display:none}}
""")
with (out/'licenses.txt').open('w') as f:
 for name in ['PeerJS-LICENSE','Lucide','Gamepad-sources','Input-Overlay-GPL2','SDL_GameControllerDB','Veyra-GPL3']:
  f.write(name+'\n'+(root/'licenses'/(name+'.txt')).read_text()+'\n')
