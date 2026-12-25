// SPDX-License-Identifier: GPL-3.0-only
// 11.0: "Диагностика": live numbers of the session. A value that is not known
// is shown as "—", never as 0. 13.4: grouped by what they are about; the rare
// counters are folded; the problem report is here too.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
ColumnLayout {
    id: diag
    spacing: 30
    readonly property bool asGuest: hub.guesting && hub.guestLive
    readonly property bool asOwner: hub.owning && hub.ownLive
    readonly property var g: asGuest ? hub.gs : ({})
    readonly property var o: asOwner ? hub.ow : ({})
    SectionCard {
        objectName: "diagNone"
        visible: !diag.asGuest && !diag.asOwner
        title: hub.tr("Сеанса нет")
        hint: hub.tr("Цифры появятся, когда начнётся показ: маршрут, пинг, кадры, скорость и ввод.")
        Btn { glyph: "play"; text: hub.tr("Играть"); onClicked: hub.openMenu("home") }
    }
    CheckCard { visible: !diag.asGuest && !diag.asOwner }
    SectionCard {
        objectName: "diagGuest"
        visible: diag.asGuest
        title: hub.tr("Вы в гостях")
        hint: hub.tr("Пинг — путь по сети туда и обратно. Задержка самой игры и экрана в него не входит.")
        Note { objectName: "diagGuestVerdict"; visible: !!g.verdict; kind: hub.verdictSide(g.verdict) === "fine" ? "good" : "warn"; title: hub.trGo(g.verdict || "") }
        StatGroup {
            title: hub.tr("Сеть"); glyph: "net"
            Stat { label: hub.tr("Маршрут"); value: hub.routeName }
            Stat { label: hub.tr("Пинг"); value: hub.num(g.rtt || undefined, " мс"); grade: hub.grade(g.rtt, 40, 90) }
            Stat { label: hub.tr("Потеряно пакетов"); value: g.net ? g.net.loss.toFixed(1) + " %" : "—"; grade: g.net ? hub.grade(g.net.loss, 1, 5) : "" }
            Stat { label: hub.tr("Джиттер"); value: hub.num(g.diag ? g.diag.jitterMs : undefined, " мс", 1); grade: hub.grade(g.diag ? g.diag.jitterMs : undefined, 5, 15) }
            Stat { label: hub.tr("Мбит/с"); value: hub.num(g.frames ? g.rate : undefined, "", 1) }
            Stat { label: hub.tr("Вернулось повтором, в с"); value: hub.num(g.net ? g.net.resent : undefined) }
            Stat { label: hub.tr("Восстановлено FEC, в с"); value: hub.num(g.net ? g.net.rebuilt : undefined) }
            Stat { label: hub.tr("Кадров потеряно за 5 с"); value: hub.num(g.net ? g.net.broken : undefined); grade: g.net ? hub.grade(g.net.broken, 0, 2) : "" }
            Stat { label: hub.tr("От вас до роутера"); value: hub.homeText(g.home); grade: hub.homeGrade(g.home) }
            Stat { label: hub.tr("У друга до роутера"); value: hub.homeText(g.ownerHome); grade: hub.homeGrade(g.ownerHome) }
        }
        StatGroup {
            title: hub.tr("Картинка"); glyph: "video"
            Stat { label: hub.tr("Показано, к/с"); value: hub.num(g.view ? g.view.shown : undefined); grade: g.view ? hub.grade(-g.view.shown, -55, -30) : "" }
            Stat { label: hub.tr("Интервал кадров"); value: g.view && g.view.gap50 ? hub.num(g.view.gap50, "", 1) + " / " + hub.num(g.view.gap95, hub.tr(" мс"), 1) : "—"; grade: g.view && g.view.gap50 ? hub.grade(g.view.gap95 / g.view.gap50, 1.6, 2.5) : "" }
            Stat { label: hub.tr("Вытеснено, к/с"); value: hub.num(g.view ? g.view.dropped : undefined); grade: g.view ? hub.grade(g.view.dropped, 1, 5) : "" }
            Stat { label: hub.tr("Декодирование"); value: hub.num(g.view && g.view.decodeMs ? g.view.decodeMs : undefined, " мс", 1); grade: g.view && g.view.decodeMs ? hub.grade(g.view.decodeMs, 8, 16) : "" }
            Stat { label: hub.tr("До экрана P95"); value: hub.num(g.view ? g.view.showMs : undefined, " мс", 1) }
            Stat { label: hub.tr("Кадры в секунду"); value: hub.num(g.frames ? g.fps : undefined); grade: g.frames ? hub.grade(-g.fps, -55, -30) : "" }
            Stat { label: hub.tr("Кадр у владельца"); value: hub.num(g.ownerMs || undefined, " мс", 1) }
            Stat { label: hub.tr("Разброс пакетов"); value: hub.num(g.spreadMs || undefined, " мс", 1) }
        }
        StatGroup {
            title: hub.tr("Звук"); glyph: "sound"
            Stat { label: hub.tr("Запас звука"); value: hub.num(g.sound ? g.sound.wait : undefined, " мс"); grade: g.sound ? hub.grade(g.sound.wait, 120, 250) : "" }
            Stat { label: hub.tr("Потеряно звука, пакетов"); value: hub.num(g.sound ? g.sound.lost : undefined) }
            Stat { label: hub.tr("Спасено защитой, пакетов"); value: hub.num(g.sound ? g.sound.saved : undefined) }
            Stat { label: hub.tr("Играет через"); value: g.sound && g.sound.device || "—" }
        }
        StatGroup {
            title: hub.tr("Геймпад"); glyph: "pad"
            Stat { label: hub.tr("Ввод"); value: g.input === "native" ? hub.tr("прямой канал") : g.input === "panel" ? hub.tr("панель") : "—" }
            Stat { label: hub.en ? "Input RTT" : "RTT ввода"; value: hub.num(g.inputRtt || undefined, " мс"); grade: hub.grade(g.inputRtt, 40, 90) }
            Stat { label: hub.tr("Опрос геймпада"); value: hub.num(g.pollHz || undefined, " Гц") }
            Stat { label: hub.tr("Частота ввода"); value: g.inRate ? g.inRate + hub.tr(" Гц") : hub.tr("авто") }
            Stat { label: hub.tr("Отклик, замер"); value: hub.num(g.resp && g.resp.now ? g.resp.now.ms : undefined, " мс") }
        }
        LabelText {
            visible: !!g.view
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 14; color: hub.dim
            text: hub.tr("Интервал кадров: обычный / 95-й процентиль. При 60 к/с ровная картинка — около 16,7 / 17 мс; если второе число вдвое больше, кадры приходят рывками. «Вытеснено» — кадры, которые не успели показать, потому что пришёл более новый.")
        }
        LabelText {
            // 13.0: jerky frames with the fast mode: suggest «Кадры: Плавнее»; say when it is on.
            objectName: "diagSmooth"
            visible: !!g.view && (g.view.paced || (g.view.gap50 > 0 && g.view.gap95 / g.view.gap50 >= 1.6 && g.view.dropped >= 1))
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 14
            color: g.view && g.view.paced ? hub.dim : hub.warnInk
            text: g.view && g.view.paced ? hub.tr("Включён плавный показ: кадры выходят по одному на обновление экрана.")
                                         : hub.tr("Кадры приходят рывками и вытесняют друг друга. Попробуйте «Видео и звук» → «Кадры: Плавнее» и подключитесь снова.")
        }
        Fold {
            width: parent.width; title: hub.tr("Для специалистов")
            StatGroup {
                title: hub.tr("Счётчики с начала сеанса"); glyph: "sliders"
                Stat { label: hub.tr("Кадров получено"); value: hub.num(g.frames) }
                Stat { label: hub.tr("Кадров пропущено"); value: hub.num(g.frames ? g.skipped : undefined) }
                Stat { label: hub.tr("Режим потерь"); value: hub.lossName(g.profile) }
                Stat { label: hub.tr("Окно потерь"); value: hub.num(g.diag ? g.diag.lossWaitMs : undefined, " мс") }
                Stat { label: hub.tr("Разрывы (NACK)"); value: g.diag ? g.diag.gaps + " / " + g.diag.gapSkips : "—" }
                Stat { label: hub.tr("FEC восстановил"); value: hub.num(g.diag ? g.diag.fec : undefined) }
                Stat { label: hub.tr("Запросы ключевого кадра"); value: hub.num(g.diag ? g.diag.plis : undefined) }
            }
            LabelText {
                visible: !!g.diag
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 14; color: hub.dim
                text: hub.tr("Разрывы: сколько раз ждали повтор потерянного пакета / сколько так и не дождались (тогда просим ключевой кадр).")
            }
            LabelText { visible: !!g.player; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 14; color: hub.dim; text: g.player || "" }
        }
    }
    SectionCard {
        objectName: "diagOwner"
        visible: diag.asOwner
        title: hub.tr("Вы показываете")
        Note { objectName: "diagOwnerVerdict"; visible: !!o.verdict && o.phase === "live"; kind: hub.verdictSide(o.verdict) === "fine" ? "good" : "warn"; title: hub.trGo(o.verdict || "") }
        StatGroup {
            title: hub.tr("Сеть"); glyph: "net"
            Stat { label: hub.tr("Маршрут"); value: hub.routeName }
            Stat { label: hub.tr("Пинг"); value: hub.num(o.rtt || undefined, " мс"); grade: hub.grade(o.rtt, 40, 90) }
            Stat { label: hub.tr("Потеряно пакетов"); value: o.phase === "live" ? (o.guestNet ? o.guestNet.loss : o.loss || 0).toFixed(1) + " %" : "—"; grade: o.phase === "live" ? hub.grade(o.guestNet ? o.guestNet.loss : o.loss, 1, 5) : "" }
            Stat { label: hub.tr("Повтором / FEC, в с"); value: o.guestNet ? Math.round(o.guestNet.resent) + " / " + Math.round(o.guestNet.rebuilt) : "—" }
            Stat { label: hub.tr("Кадров потеряно за 5 с"); value: hub.num(o.guestNet ? o.guestNet.broken : undefined); grade: o.guestNet ? hub.grade(o.guestNet.broken, 0, 2) : "" }
            Stat { label: hub.tr("От вас до роутера"); value: hub.homeText(o.home); grade: hub.homeGrade(o.home) }
            Stat { label: hub.tr("У друга до роутера"); value: hub.homeText(o.guestHome); grade: hub.homeGrade(o.guestHome) }
            Stat { label: hub.tr("Оценка канала, Мбит/с"); value: o.bwe ? "~" + o.bwe : hub.tr("нет данных"); grade: o.bwe && o.target ? hub.grade(o.target / o.bwe, 0.9, 1.1) : "" }
            Stat { label: hub.tr("Цель, Мбит/с"); value: hub.num(o.target || undefined) }
            Stat { label: hub.tr("Мбит/с"); value: hub.num(o.phase === "live" ? o.rate : undefined, "", 1) }
            Stat { label: hub.tr("Очередь отправки, мс"); value: o.phase === "live" && o.queuePeakMs !== undefined ? hub.num(o.queueMs, "", 1) + " / " + hub.num(o.queuePeakMs, "", 1) : "—"; grade: o.phase === "live" && o.queuePeakMs !== undefined ? hub.grade(o.queuePeakMs, 15, 35) : "" }
        }
        StatGroup {
            title: hub.tr("Что видит друг"); glyph: "video"
            Stat { label: hub.tr("У друга показано, к/с"); value: hub.num(o.guestView ? o.guestView.shown : undefined); grade: o.guestView ? hub.grade(-o.guestView.shown, -55, -30) : "" }
            Stat { label: hub.tr("У друга интервал кадров"); value: o.guestView && o.guestView.gap50 ? hub.num(o.guestView.gap50, "", 1) + " / " + hub.num(o.guestView.gap95, hub.tr(" мс"), 1) : "—"; grade: o.guestView && o.guestView.gap50 ? hub.grade(o.guestView.gap95 / o.guestView.gap50, 1.6, 2.5) : "" }
            Stat { label: hub.tr("У друга вытеснено, к/с"); value: hub.num(o.guestView ? o.guestView.dropped : undefined); grade: o.guestView ? hub.grade(o.guestView.dropped, 1, 5) : "" }
            Stat { label: hub.tr("У друга декодирование"); value: hub.num(o.guestView && o.guestView.decodeMs ? o.guestView.decodeMs : undefined, " мс", 1) }
            Stat { label: hub.tr("Версия друга"); value: o.peer || (o.peerAge === "old" ? hub.tr("до 13.3") : "—"); grade: o.peerAge === "old" ? "warn" : "" }
        }
        StatGroup {
            title: hub.tr("Этот ПК"); glyph: "devices"
            Stat { label: hub.tr("Отправляем"); value: o.vheight ? o.vheight + "p" + (o.vfps ? o.vfps : "") : "—" }
            Stat { label: hub.tr("Кодировщик"); value: o.encoder || "—" }
            Stat { label: hub.tr("Источник"); value: o.source === "frame" ? hub.tr("Кадр Veyra") : o.source === "window" ? hub.tr("Окно Veyra") + (o.fellBack ? hub.tr(" (запасной)") : "") : "—"; grade: o.fellBack ? "warn" : "" }
            Stat { label: hub.tr("Режим потерь"); value: hub.lossName(o.profile) }
            Stat { label: hub.tr("Кодек"); value: o.vcodec === "av1" ? "AV1" : o.vcodec === "hevc" ? "H.265" : o.vcodec ? "H.264" : "—" }
            Stat { label: hub.tr("Перезапуски видео / звука"); value: (o.mediaRetries || 0) + " / " + (o.audioRetries || 0); grade: (o.mediaRetries || 0) + (o.audioRetries || 0) > 2 ? "warn" : "" }
        }
        StatGroup {
            title: hub.tr("Геймпад"); glyph: "pad"
            Stat { label: "Xbox"; value: o.xbox === "ready" ? hub.tr("готов") : o.xbox === "loading" ? hub.tr("подключается") : hub.tr("не подключён") }
            Stat { label: hub.tr("Ввод"); value: o.armed ? hub.tr("у друга") : hub.tr("у вас") }
            Stat { label: hub.tr("Отклик у друга"); value: hub.num(o.resp ? o.resp.ms : undefined, " мс") }
            Stat { label: hub.tr("Последний ввод"); value: o.armed && o.inputAgeMs >= 0 ? hub.num(o.inputAgeMs, hub.tr(" мс назад")) : "—" }
        }
        LabelText { visible: !!o.note; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 14; color: hub.dim; text: hub.trGo(o.note || "") }
    }
    SectionCard {
        objectName: "diagReport"
        title: hub.tr("Что-то не так?")
        hint: hub.tr("Отчёт соберёт в один файл цифры и события этого ПК. Кодов, ключей и паролей в нём нет. Лучше всего сделать его сразу после плохой игры и на обоих ПК.")
        Flow {
            width: parent.width; spacing: 10
            ReportButton { }
            Btn {
                objectName: "diagMeasure"
                visible: diag.asGuest
                flat: true; glyph: copied ? "check" : "copy"; text: copied ? hub.tr("Скопировано") : hub.tr("Данные для замера")
                property bool copied: false
                // MEASURE-RU.md: versions, RTT, input and video counters as JSON in the clipboard
                onClicked: { hub.copyText(hub.vyView.guest(JSON.stringify({ op: "measure" }))); copied = true; copiedD.restart() }
                Timer { id: copiedD; interval: 1800; onTriggered: parent.copied = false }
            }
        }
        LabelText { visible: !!hub.rep.file; width: parent.width; wrapMode: Text.WrapAnywhere; font.pixelSize: 14; color: hub.dim; text: hub.rep.file || "" }
    }
}
