// SPDX-License-Identifier: GPL-3.0-only
#include "Dots.hpp"
#include <QFontMetricsF>
#include <QImageReader>
#include <QPainter>
#include <QQmlFile>
#include <QQuickWindow>
#include <QTimerEvent>
#include <QtQml/qqml.h>
#include <algorithm>
#include <cmath>
#include <cstring>

namespace {
constexpr float kPi = 3.14159265f;
struct Glyph { char c; const char* rows[7]; };
const Glyph kFont[] = {
    {'0', {"01110","10001","10001","10001","10001","10001","01110"}}, {'1', {"00100","01100","00100","00100","00100","00100","01110"}},
    {'2', {"01110","10001","00001","00110","01000","10000","11111"}}, {'3', {"11110","00001","00001","01110","00001","00001","11110"}},
    {'4', {"00010","00110","01010","10010","11111","00010","00010"}}, {'5', {"11111","10000","11110","00001","00001","10001","01110"}},
    {'6', {"00110","01000","10000","11110","10001","10001","01110"}}, {'7', {"11111","00001","00010","00100","01000","01000","01000"}},
    {'8', {"01110","10001","10001","01110","10001","10001","01110"}}, {'9', {"01110","10001","10001","01111","00001","00010","01100"}},
    {'A', {"01110","10001","10001","11111","10001","10001","10001"}}, {'B', {"11110","10001","10001","11110","10001","10001","11110"}},
    {'C', {"01110","10001","10000","10000","10000","10001","01110"}}, {'D', {"11110","10001","10001","10001","10001","10001","11110"}},
    {'E', {"11111","10000","10000","11110","10000","10000","11111"}}, {'F', {"11111","10000","10000","11110","10000","10000","10000"}},
    {'G', {"01110","10001","10000","10111","10001","10001","01110"}}, {'H', {"10001","10001","10001","11111","10001","10001","10001"}},
    {'I', {"111","010","010","010","010","010","111"}},               {'J', {"00111","00010","00010","00010","00010","10010","01100"}},
    {'K', {"10001","10010","10100","11000","10100","10010","10001"}}, {'L', {"10000","10000","10000","10000","10000","10000","11111"}},
    {'M', {"10001","11011","10101","10101","10001","10001","10001"}}, {'N', {"10001","11001","10101","10011","10001","10001","10001"}},
    {'O', {"01110","10001","10001","10001","10001","10001","01110"}}, {'P', {"11110","10001","10001","11110","10000","10000","10000"}},
    {'Q', {"01110","10001","10001","10001","10101","10010","01101"}}, {'R', {"11110","10001","10001","11110","10100","10010","10001"}},
    {'S', {"01111","10000","10000","01110","00001","00001","11110"}}, {'T', {"11111","00100","00100","00100","00100","00100","00100"}},
    {'U', {"10001","10001","10001","10001","10001","10001","01110"}}, {'V', {"10001","10001","10001","10001","10001","01010","00100"}},
    {'W', {"10001","10001","10001","10101","10101","11011","10001"}}, {'X', {"10001","10001","01010","00100","01010","10001","10001"}},
    {'Y', {"10001","10001","01010","00100","00100","00100","00100"}}, {'Z', {"11111","00001","00010","00100","01000","10000","11111"}},
    {'p', {"00000","00000","11110","10001","11110","10000","10000"}}, {'%', {"11001","11010","00010","00100","01000","01011","10011"}},
    {':', {"0","0","1","0","1","0","0"}},                            {'.', {"0","0","0","0","0","0","1"}},
    {',', {"00","00","00","00","00","01","10"}},                     {'-', {"000","000","000","111","000","000","000"}},
    {'+', {"00000","00100","00100","11111","00100","00100","00000"}}, {'/', {"00001","00001","00010","00100","01000","10000","10000"}},
    {' ', {"00","00","00","00","00","00","00"}},                     {'?', {"01110","10001","00001","00110","00100","00000","00100"}},
};
float clamp01(float v) { return v < 0 ? 0 : v > 1 ? 1 : v; }
QColor colorAt(const QVariantList& l, qsizetype i) { return l[std::min(i, l.size() - 1)].value<QColor>(); }
}

DotItem::DotItem(QQuickItem* parent) : QQuickPaintedItem(parent) { setAntialiasing(true); }
qreal DotItem::ratio() const { return window() ? window()->effectiveDevicePixelRatio() : 1.0; }
qreal DotItem::step() const {
    const qreal d = ratio();
    return std::max<qreal>(1, std::floor(pitch_ * d + 0.3)) / d;
}
void DotItem::redo() { if (isComponentComplete()) { measure(); update(); } }
void DotItem::componentComplete() { QQuickPaintedItem::componentComplete(); measure(); update(); }
void DotItem::itemChange(ItemChange change, const ItemChangeData& value) {
    QQuickPaintedItem::itemChange(change, value);
    if (change == ItemDevicePixelRatioHasChanged || change == ItemSceneChange) redo();
}
void DotItem::geometryChange(const QRectF& now, const QRectF& was) {
    QQuickPaintedItem::geometryChange(now, was);
    if (now.size() != was.size()) update();
}
void DotItem::dot(QPainter* p, qreal x, qreal y, qreal r, const QColor& c) const {
    p->setBrush(c);
    p->drawEllipse(QPointF(x, y), r, r);
}

// ---- digits
const char* const* DotLed::glyph(QChar c) {
    const char l = c.toLatin1();
    for (const auto& g : kFont) if (g.c == l) return g.rows;
    if (c == QChar(0x2212) || c == QChar(0x2014) || c == QChar(0x2013)) return glyph(QLatin1Char('-'));
    if (c == QChar(0xa0) || c == QChar(0x202f)) return glyph(QLatin1Char(' '));
    if (c.isLower() && c != c.toUpper()) return glyph(c.toUpper());
    return glyph(QLatin1Char('?'));
}
void DotLed::measure() {
    int n = 0;
    for (const QChar c : text_) n += int(std::strlen(glyph(c)[0])) + 1;
    setImplicitSize(std::max(0, n - 1) * step(), 7 * step());
}
void DotLed::paint(QPainter* p) {
    p->setPen(Qt::NoPen);
    const qreal s = step();
    qreal x = 0;
    for (const QChar c : text_) {
        const char* const* g = glyph(c);
        const int w = int(std::strlen(g[0]));
        for (int j = 0; j < 7; j++) for (int i = 0; i < w; i++) {
            const bool on = g[j][i] == '1';
            if (on) dot(p, x + (i + .5) * s, (j + .5) * s, s * .42, color_);
            else if (w == 5 && rest_.alpha()) dot(p, x + (i + .5) * s, (j + .5) * s, s * .17, rest_);
        }
        x += (w + 1) * s;
    }
}

// ---- rows and columns
void DotGrid::measure() { setImplicitSize(columns_ * step(), rows_ * step()); }
void DotGrid::paint(QPainter* p) {
    p->setPen(Qt::NoPen);
    const qreal s = step();
    std::vector<QColor> c;
    for (const auto& v : palette_) c.push_back(v.value<QColor>());
    for (int j = 0, n = 0; j < rows_; j++) for (int i = 0; i < columns_; i++, n++) {
        const char k = n < cells_.size() ? cells_[n].toLatin1() : '-';
        if (k == '.') continue;
        const int at = k >= '0' && k <= '9' ? k - '0' : k >= 'a' && k <= 'z' ? k - 'a' + 10 : -1;
        dot(p, (i + .5) * s, (j + .5) * s, s * fill_, at >= 0 && at < int(c.size()) ? c[at] : rest_);
    }
}

// ---- a gauge
void DotRing::paint(QPainter* p) {
    p->setPen(Qt::NoPen);
    const qreal z = std::min(width(), height()), k = z / 156;
    constexpr int n = 30;
    for (int row = 0; row < 2; row++) for (int i = 0; i < n; i++) {
        const qreal a = (135 + 270.0 * i / (n - 1)) * kPi / 180, r = z / 2 - (7 + row * 11) * k;
        dot(p, z / 2 + std::cos(a) * r, z / 2 + std::sin(a) * r, (row ? 2.6 : 4.2) * k, qreal(i) / (n - 1) <= value_ ? color_ : rest_);
    }
}

// ---- the sign of a friend
void DotSign::paint(QPainter* p) {
    p->setPen(Qt::NoPen);
    quint32 h = 2166136261u;
    for (const QChar c : seed_) h = (h ^ c.unicode()) * 16777619u;
    qint64 r = h % 2147483646u + 1;
    for (int i = 0; i < 3; i++) r = r * 16807 % 2147483647;
    const auto next = [&r] { r = r * 16807 % 2147483647; return double(r) / 2147483647.0; };
    double a[6][6]{};
    for (int i = 0; i < 6; i++) for (int j = 0; j <= i; j++) { const double v = next(); a[i][j] = v > .52 ? .45 : v > .34 ? .24 : .1; }
    const qreal z = std::min(width(), height()), s = z / 11;
    for (int j = 0; j < 11; j++) for (int i = 0; i < 11; i++) {
        if (std::hypot(i - 5, j - 5) > 5.9) continue;
        const int x = std::max(std::abs(i - 5), std::abs(j - 5)), y = std::min(std::abs(i - 5), std::abs(j - 5));
        const double q = a[x][y];
        dot(p, (i + .5) * s, (j + .5) * s, s * q, q < .12 ? rest_ : color_);
    }
}

// ---- a name
void DotWord::measure() {
    // the size is tried first; the step of the dots follows it, about 22 to a line of
    // text and never finer than three pixels: finer ones run into grey
    constexpr int k = 4;
    const auto make = [&](qreal px) { QFont f(family_); f.setPixelSize(std::max(1, qRound(px))); f.setWeight(QFont::Bold); f.setHintingPreference(QFont::PreferNoHinting); return f; };
    shown_ = text_.simplified();
    real_ = size_;
    if (shown_.isEmpty() || size_ < 8) { nx_ = ny_ = 0; cover_.clear(); setImplicitSize(0, 0); return; }
    const qreal wide = QFontMetricsF(make(1000)).horizontalAdvance(shown_) / 1000 * size_;
    if (room_ > 0 && wide > room_) real_ = std::max(size_ * .5, size_ * room_ / wide);
    const qreal d = ratio();
    p_ = std::max<qreal>(3, std::floor(real_ / 22 * d + .3)) / d;
    const QFont f = make(real_ / p_ * k);
    const QFontMetricsF m(f);
    if (room_ > 0) shown_ = m.elidedText(shown_, Qt::ElideRight, room_ / p_ * k);
    // the height of capitals and what hangs below the line
    const qreal up = m.capHeight() * 1.12, down = m.descent() * .82;
    nx_ = int(std::ceil(m.horizontalAdvance(shown_) / k)) + 1;
    ny_ = int(std::ceil((up + down) / k));
    QImage im(nx_ * k, ny_ * k, QImage::Format_Alpha8);
    im.fill(0);
    {
        QPainter q(&im);
        q.setRenderHint(QPainter::TextAntialiasing);
        q.setFont(f);
        q.setPen(Qt::white);
        q.drawText(QPointF(0, std::round(up / k) * k), shown_);
    }
    cover_.assign(size_t(nx_) * ny_, 0);
    for (int j = 0; j < ny_; j++) for (int i = 0; i < nx_; i++) {
        int n = 0;
        for (int y = 0; y < k; y++) { const uchar* row = im.constScanLine(j * k + y) + i * k; for (int x = 0; x < k; x++) n += row[x]; }
        cover_[size_t(j) * nx_ + i] = n / float(k * k * 255);
    }
    setImplicitSize(nx_ * p_, ny_ * p_);
}
void DotWord::paint(QPainter* p) {
    p->setPen(Qt::NoPen);
    for (int j = 0; j < ny_; j++) for (int i = 0; i < nx_; i++) {
        const float a = cover_[size_t(j) * nx_ + i];
        if (a >= .2f) dot(p, (i + .5) * p_, (j + .5) * p_, p_ * (.2 + (p_ * ratio() < 4.5 ? .32 : .28) * std::min(1.f, a * 1.1f)), color_);
    }
}

// ---- around the game
void DotHalo::paint(QPainter* p) {
    const qreal s = step();
    const int nx = int(std::ceil(width() / s)), ny = int(std::ceil(height() / s));
    if (nx < 1 || ny < 1) return;
    if (source_.isEmpty()) { // no picture yet: the friend's own light, from corner to corner
        small_ = QImage(3, 2, QImage::Format_RGB32);
        for (int i = 0; i < 6; i++) small_.setPixelColor(i % 3, i / 3, colors_.isEmpty() ? QColor(Qt::black) : colorAt(colors_, i < 3 ? i : i - 2));
        have_.clear();
    } else if (have_ != source_ || small_.isNull()) {
        have_ = source_;
        QImageReader r(QQmlFile::urlToLocalFileOrQrc(source_));
        small_ = r.read();
        if (!small_.isNull()) small_ = small_.scaled(24, 14, Qt::IgnoreAspectRatio, Qt::SmoothTransformation).convertToFormat(QImage::Format_RGB32);
    }
    p->setPen(Qt::NoPen);
    const QImage im = small_.isNull() ? QImage() : small_.scaled(nx, ny, Qt::IgnoreAspectRatio, Qt::SmoothTransformation);
    for (int j = 0; j < ny; j++) for (int i = 0; i < nx; i++) {
        const qreal x = (i + .5) * s, y = (j + .5) * s;
        if (hole_.contains(x, y)) continue;
        const qreal dx = std::max({hole_.left() - x, x - hole_.right(), 0.0}), dy = std::max({hole_.top() - y, y - hole_.bottom(), 0.0});
        const qreal k = im.isNull() ? 0 : std::max(0.0, 1 - std::hypot(dx, dy) / reach_);
        if (k < .04) { dot(p, x, y, s * .09, rest_); continue; }
        int r, g, b;
        QColor::fromRgb(im.pixel(i, j)).getRgb(&r, &g, &b);
        const int most = std::max({r, g, b, 1}), mid = (r + g + b) / 3;
        const auto lift = [&](int v) { return std::clamp(int((mid + (v - mid) * 1.7) * std::min(2.4, 235.0 / most)), 0, 255); };
        // a glow, not a string of lamps: it must not outshine the game
        dot(p, x, y, s * (.09 + .25 * k * std::min(1.0, .35 + most / 170.0)), QColor(lift(r), lift(g), lift(b), int(255 * (.2 + .45 * k * k))));
    }
}

// ---- the wave
namespace {
struct Ribbon { float y, A, f, p, s, w, g, q; };
constexpr Ribbon kRibbons[] = {{.42f, .24f, 1.7f, .4f, .32f, .26f, 1.25f, .7f}, {.46f, .20f, 2.3f, 2.6f, -.24f, .20f, 1.9f, 2.2f}, {.40f, .27f, 1.2f, 4.4f, .2f, .34f, .8f, 4.0f}};
constexpr int kLevels = 32;
constexpr float kLeast = .05f, kMost = .46f;
}
DotWave::Ink DotWave::wanted() const {
    Ink o{};
    for (int i = 0; i < 3; i++) {
        QColor c(0x5a, 0x5a, 0x64);
        if (!colors_.isEmpty()) c = colorAt(colors_, i);
        o[i * 3] = c.red(); o[i * 3 + 1] = c.green(); o[i * 3 + 2] = c.blue();
    }
    return o;
}
void DotWave::settle() { life_ = flat_ ? 0 : 1; push_ = 1; ink_ = wanted(); set_ = true; }
void DotWave::componentComplete() { DotItem::componentComplete(); redo(); }
void DotWave::redo() {
    if (!isComponentComplete()) return;
    mask_.clear();
    if (!running_ || !set_) settle();
    if (running_ && !timer_.isActive() && !(flat_ && life_ <= 0)) { clock_.start(); timer_.start(40, Qt::PreciseTimer, this); }
    if (!running_) timer_.stop();
    update();
}
void DotWave::timerEvent(QTimerEvent* e) {
    if (e->timerId() != timer_.timerId()) { DotItem::timerEvent(e); return; }
    const float dt = std::min(.1f, clock_.restart() / 1000.f), soft = 1 - std::exp(-dt * 6);
    t_ += dt * (lively_ ? 2.6 : 1);
    const float goal = flat_ ? 0 : 1;
    life_ += (goal - life_) * soft;
    if (std::abs(goal - life_) < .01f) life_ = goal;
    push_ += ((lively_ ? 1.35f : 1) - push_) * (1 - std::exp(-dt * 2.5f));
    const Ink w = wanted();
    for (size_t i = 0; i < ink_.size(); i++) ink_[i] += (w[i] - ink_[i]) * soft;
    if (flat_ && life_ <= 0) timer_.stop();
    update();
}
void DotWave::paint(QPainter* painter) {
    const qreal d = ratio();
    const int W = qRound(width() * d), H = qRound(height() * d), P = std::max(2, int(std::floor(pitch_ * d + .3)));
    const int nx = W / P, ny = H / P;
    if (nx < 2 || ny < 2) return;
    if (page_.size() != QSize(nx * P, ny * P)) { page_ = QImage(nx * P, ny * P, QImage::Format_ARGB32_Premultiplied); mask_.clear(); }
    if (stampPitch_ != P) { // one round dot of every size, once
        stampPitch_ = P;
        stamps_.assign(size_t(kLevels) * P * P, 0);
        for (int l = 0; l < kLevels; l++) {
            const float r = P * (kLeast + (kMost - kLeast) * l / (kLevels - 1)), c = P / 2.f;
            for (int y = 0; y < P; y++) for (int x = 0; x < P; x++) {
                int in = 0;
                for (int sy = 0; sy < 8; sy++) for (int sx = 0; sx < 8; sx++) if (std::hypot(x + (sx + .5f) / 8 - c, y + (sy + .5f) / 8 - c) <= r) in++;
                stamps_[(size_t(l) * P + y) * P + x] = uchar(in * 255 / 64);
            }
        }
    }
    const size_t cells = size_t(nx) * ny;
    if (mask_.size() != cells) { // where light may fall: does not change from frame to frame
        mask_.assign(cells, 1);
        const float s = float(P / d), w = float(width()), h = float(height()), R = float(radius_);
        for (int j = 0; j < ny; j++) for (int i = 0; i < nx; i++) {
            const float x = (i + .5f) * s, y = (j + .5f) * s;
            float m = 1;
            if (above_.y() > above_.x()) m *= clamp01((y / h - float(above_.x())) / float(above_.y() - above_.x()));
            if (below_.y() > below_.x()) m *= clamp01((float(below_.y()) - y / h) / float(below_.y() - below_.x()));
            if (x / w > upTo_) m *= .1f;
            if (hole_.width() > 0) {
                const float rx = float(hole_.width() / 2), ry = float(hole_.height() / 2), q = std::hypot((x - float(hole_.center().x())) / rx, (y - float(hole_.center().y())) / ry);
                m *= clamp01((q - 1) * std::min(rx, ry) / float(std::max<qreal>(1, soft_)));
            }
            if (R > 0) { // the corners of the tile
                const float ax = x < R ? R - x : x > w - R ? x - w + R : 0, ay = y < R ? R - y : y > h - R ? y - h + R : 0;
                if (ax > 0 && ay > 0 && std::hypot(ax, ay) > R - s * .45f) m = -1;
            }
            mask_[size_t(j) * nx + i] = m;
        }
    }
    lit_.assign(cells * 3, 0);
    const float h = ny, amp = float(amp_) * push_ * life_, t = float(t_);
    if (life_ > 0) for (const Ribbon& r : kRibbons) for (int i = 0; i < nx; i++) {
        const float u = (i + .5f) / nx * float(span_) + float(from_);
        const float mid = h * (middle_ > 0 ? float(middle_) : r.y) + r.A * h * amp * (.62f * std::sin(u * kPi * r.f + r.p + t * r.s) + .38f * std::sin(u * kPi * r.f * .47f + r.p * 2.1f - t * r.s * .7f));
        const float turn = std::sin(u * kPi * r.g + r.q + t * r.s * .8f), thin = .13f + .87f * std::abs(turn), half = std::max(.6f, h * r.w * thin * float(wide_) * life_);
        const float dense = std::min(1.5f, .40f / thin) * float(glow_) * (.35f + .65f * life_), side = turn < 0 ? -1.f : 1.f;
        for (int j = std::max(0, int((mid - half))); j < ny && j < mid + half; j++) {
            const float k = (j + .5f - mid) / half;
            if (k < -1 || k > 1) continue;
            const float k2 = k * k, a = std::abs(k), I = dense * (.16f + .36f * (.5f + .5f * k * side) + .85f * k2 * k2 * a) * (1 - .25f * k2 * k2 * k2 * k2 * k2 * k2 * k2);
            const float z = clamp01(u * .72f + (k * .5f + .5f) * .28f) * 1.999f, e = z - int(z);
            const float* c = ink_.data() + int(z) * 3;
            float* o = lit_.data() + (size_t(j) * nx + i) * 3;
            for (int m = 0; m < 3; m++) o[m] += (c[m] + (c[m + 3] - c[m]) * e) * I;
        }
    }
    // nobody there: the light gathers into one line
    const int still = life_ < .5f ? std::clamp(int(h * (middle_ > 0 ? middle_ : .42)), 0, ny - 1) : -1;
    const QRgb calm = qPremultiply(color_.rgba());
    const bool day = light();
    const QRgb rest = qPremultiply(rest_.rgba());
    const int least = int(std::lround((.07f - kLeast) / (kMost - kLeast) * (kLevels - 1)));
    auto* bits = reinterpret_cast<QRgb*>(page_.bits());
    const qsizetype line = page_.bytesPerLine() / 4;
    for (int j = 0; j < ny; j++) for (int i = 0; i < nx; i++) {
        const size_t n = size_t(j) * nx + i;
        const float m = mask_[n], *v = lit_.data() + n * 3;
        float r = v[0] * m, g = v[1] * m, b = v[2] * m;
        const float most = std::max({r, g, b});
        int level = least;
        QRgb c = rest;
        if (m < 0) level = -1;
        else if (most >= 9) {
            const float l = std::sqrt(clamp01(most / 215));
            level = std::clamp(int(std::lround((.07f + (.43f - .07f) * l * std::sqrt(l) - kLeast) / (kMost - kLeast) * (kLevels - 1))), 0, kLevels - 1);
            if (day) { // by day the brighter dot is the deeper one
                const float k = 255 / most, deep = most > 255 ? std::max(.72f, 1 - (most - 255) * .0016f) : 1, a = clamp01(.38f + most / 260);
                c = qRgba(int(r * k * deep * a), int(g * k * deep * a), int(b * k * deep * a), int(255 * a));
            } else {
                const float over = most > 255 ? (most - 255) * .55f : 0, k = most > 255 ? 255 / most : std::clamp(120 / most, 1.f, 1.7f);
                c = qRgb(std::min(255, int(r * k + over)), std::min(255, int(g * k + over)), std::min(255, int(b * k + over)));
            }
        }
        if (j == still && m > 0 && most < 60) { c = calm; level = std::max(least, int((1 - 2 * life_) * kLevels * .5f)); }
        const uint rb = c & 0xff00ff, ag = c >> 8 & 0xff00ff;
        QRgb* o = bits + j * P * line + i * P;
        if (level < 0) { for (int y = 0; y < P; y++, o += line) std::memset(o, 0, size_t(P) * 4); continue; }
        const uchar* st = stamps_.data() + size_t(level) * P * P;
        for (int y = 0; y < P; y++, o += line, st += P) for (int x = 0; x < P; x++) {
            const uint a = st[x] + (st[x] >> 7);
            o[x] = (rb * a >> 8 & 0xff00ff) | (ag * a & 0xff00ff00);
        }
    }
    page_.setDevicePixelRatio(1);
    painter->setRenderHint(QPainter::SmoothPixmapTransform, false);
    painter->drawImage(QRectF(0, 0, nx * P / d, ny * P / d), page_);
}

void registerDots(const char* uri) {
    qmlRegisterType<DotLed>(uri, 1, 0, "DotLed");
    qmlRegisterType<DotGrid>(uri, 1, 0, "DotGrid");
    qmlRegisterType<DotRing>(uri, 1, 0, "DotRing");
    qmlRegisterType<DotSign>(uri, 1, 0, "DotSign");
    qmlRegisterType<DotWord>(uri, 1, 0, "DotWord");
    qmlRegisterType<DotHalo>(uri, 1, 0, "DotHalo");
    qmlRegisterType<DotWave>(uri, 1, 0, "DotWave");
}
