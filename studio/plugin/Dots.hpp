// SPDX-License-Identifier: GPL-3.0-only
// 18.0: everything on the Together screens that is made of dots. Qt Quick has no
// cheap way to draw thousands of circles without shaders, and half of the PCs draw
// Veyra with the processor: here a whole wave costs a fraction of a millisecond.
#pragma once
#include <QBasicTimer>
#include <QColor>
#include <QElapsedTimer>
#include <QImage>
#include <QPointF>
#include <QRectF>
#include <QQuickPaintedItem>
#include <QString>
#include <QUrl>
#include <QVariantList>
#include <array>
#include <vector>

#define DOT_PROP(type, name, set, value) \
    type name() const { return name##_; } \
    void set(const type& v) { if (name##_ == v) return; name##_ = v; emit changed(); redo(); } \
    type name##_{value};
// the same for what the others are counted from: with one signal for all of them
// "rows" set from "pitch" would look to QML like a binding that feeds itself
#define DOT_SHAPE(type, name, set, value) \
    type name() const { return name##_; } \
    void set(const type& v) { if (name##_ == v) return; name##_ = v; emit name##Changed(); redo(); } \
    type name##_{value};

// The base: a sheet of dots whose step is a whole number of the screen's pixels,
// so that all of them look the same at any Windows scale.
class DotItem : public QQuickPaintedItem {
    Q_OBJECT
    Q_PROPERTY(qreal pitch READ pitch WRITE setPitch NOTIFY pitchChanged)
    Q_PROPERTY(QColor color READ color WRITE setColor NOTIFY changed)
    Q_PROPERTY(QColor rest READ rest WRITE setRest NOTIFY changed)
public:
    explicit DotItem(QQuickItem* parent = nullptr);
    DOT_SHAPE(qreal, pitch, setPitch, 10)
    DOT_PROP(QColor, color, setColor, QColor(Qt::white))
    DOT_PROP(QColor, rest, setRest, QColor(0x26, 0x26, 0x2d))
signals:
    void changed();
    void pitchChanged();
protected:
    virtual void measure() {}
    virtual void redo();
    void componentComplete() override;
    void itemChange(ItemChange change, const ItemChangeData& value) override;
    void geometryChange(const QRectF& now, const QRectF& was) override;
    qreal ratio() const;
    qreal step() const; // the pitch, a whole number of pixels, in the units of the page
    void dot(QPainter* p, qreal x, qreal y, qreal r, const QColor& c) const;
};

// Digits and Latin letters on a 5x7 board.
class DotLed : public DotItem {
    Q_OBJECT
    Q_PROPERTY(QString text READ text WRITE setText NOTIFY changed)
public:
    using DotItem::DotItem;
    DOT_PROP(QString, text, setText, QString())
    void paint(QPainter* p) override;
    static const char* const* glyph(QChar c);
protected:
    void measure() override;
};

// Rows and columns: "cells" has a character for each, an index into "palette" or '.'.
class DotGrid : public DotItem {
    Q_OBJECT
    Q_PROPERTY(int columns READ columns WRITE setColumns NOTIFY columnsChanged)
    Q_PROPERTY(int rows READ rows WRITE setRows NOTIFY rowsChanged)
    Q_PROPERTY(QString cells READ cells WRITE setCells NOTIFY changed)
    Q_PROPERTY(QVariantList palette READ palette WRITE setPalette NOTIFY changed)
    Q_PROPERTY(qreal fill READ fill WRITE setFill NOTIFY changed)
public:
    using DotItem::DotItem;
    DOT_SHAPE(int, columns, setColumns, 0)
    DOT_SHAPE(int, rows, setRows, 0)
    DOT_PROP(QString, cells, setCells, QString())
    DOT_PROP(QVariantList, palette, setPalette, QVariantList())
    DOT_PROP(qreal, fill, setFill, 0.37)
    void paint(QPainter* p) override;
signals:
    void columnsChanged();
    void rowsChanged();
protected:
    void measure() override;
};

// A gauge: two rows of dots along three quarters of a circle.
class DotRing : public DotItem {
    Q_OBJECT
    Q_PROPERTY(qreal value READ value WRITE setValue NOTIFY changed)
public:
    using DotItem::DotItem;
    DOT_PROP(qreal, value, setValue, -1)
    void paint(QPainter* p) override;
};

// The sign of a friend: a fourfold pattern that follows from the friend's id.
class DotSign : public DotItem {
    Q_OBJECT
    Q_PROPERTY(QString seed READ seed WRITE setSeed NOTIFY changed)
public:
    using DotItem::DotItem;
    DOT_PROP(QString, seed, setSeed, QString())
    void paint(QPainter* p) override;
};

// A name: any letters, seen through the sheet. Too long a name gets smaller, then shorter.
class DotWord : public DotItem {
    Q_OBJECT
    Q_PROPERTY(QString text READ text WRITE setText NOTIFY changed)
    Q_PROPERTY(QString family READ family WRITE setFamily NOTIFY changed)
    Q_PROPERTY(qreal size READ size WRITE setSize NOTIFY changed)
    Q_PROPERTY(qreal room READ room WRITE setRoom NOTIFY changed)
public:
    using DotItem::DotItem;
    DOT_PROP(QString, text, setText, QString())
    DOT_PROP(QString, family, setFamily, QString())
    DOT_PROP(qreal, size, setSize, 96)
    DOT_PROP(qreal, room, setRoom, 0)
    void paint(QPainter* p) override;
protected:
    void measure() override;
private:
    QString shown_;
    qreal real_{0}, p_{1};
    int nx_{0}, ny_{0};
    std::vector<float> cover_;
};

// Dots around the game in the colours of its picture.
class DotHalo : public DotItem {
    Q_OBJECT
    Q_PROPERTY(QUrl source READ source WRITE setSource NOTIFY changed)
    Q_PROPERTY(QRectF hole READ hole WRITE setHole NOTIFY changed)
    Q_PROPERTY(qreal reach READ reach WRITE setReach NOTIFY changed)
    Q_PROPERTY(QVariantList colors READ colors WRITE setColors NOTIFY changed)
public:
    using DotItem::DotItem;
    DOT_PROP(QUrl, source, setSource, QUrl())
    DOT_PROP(QRectF, hole, setHole, QRectF())
    DOT_PROP(qreal, reach, setReach, 190)
    DOT_PROP(QVariantList, colors, setColors, QVariantList())
    void paint(QPainter* p) override;
private:
    QImage small_;
    QUrl have_;
};

// Ribbons of light seen through the sheet: the friend is there. No friend: a line.
class DotWave : public DotItem {
    Q_OBJECT
    Q_PROPERTY(QVariantList colors READ colors WRITE setColors NOTIFY changed)
    Q_PROPERTY(bool running READ running WRITE setRunning NOTIFY changed)
    Q_PROPERTY(bool flat READ flat WRITE setFlat NOTIFY changed)
    Q_PROPERTY(bool light READ light WRITE setLight NOTIFY changed)
    Q_PROPERTY(bool lively READ lively WRITE setLively NOTIFY changed)
    Q_PROPERTY(qreal amp READ amp WRITE setAmp NOTIFY changed)
    Q_PROPERTY(qreal wide READ wide WRITE setWide NOTIFY changed)
    Q_PROPERTY(qreal glow READ glow WRITE setGlow NOTIFY changed)
    Q_PROPERTY(qreal middle READ middle WRITE setMiddle NOTIFY changed)
    Q_PROPERTY(qreal from READ from WRITE setFrom NOTIFY changed)
    Q_PROPERTY(qreal span READ span WRITE setSpan NOTIFY changed)
    Q_PROPERTY(qreal upTo READ upTo WRITE setUpTo NOTIFY changed)
    Q_PROPERTY(QPointF above READ above WRITE setAbove NOTIFY changed)
    Q_PROPERTY(QPointF below READ below WRITE setBelow NOTIFY changed)
    Q_PROPERTY(QRectF hole READ hole WRITE setHole NOTIFY changed)
    Q_PROPERTY(qreal soft READ soft WRITE setSoft NOTIFY changed)
    Q_PROPERTY(qreal radius READ radius WRITE setRadius NOTIFY changed)
public:
    using DotItem::DotItem;
    DOT_PROP(QVariantList, colors, setColors, QVariantList())
    DOT_PROP(bool, running, setRunning, false)
    DOT_PROP(bool, flat, setFlat, false)
    DOT_PROP(bool, light, setLight, false)
    DOT_PROP(bool, lively, setLively, false)
    DOT_PROP(qreal, amp, setAmp, 1)
    DOT_PROP(qreal, wide, setWide, 1)
    DOT_PROP(qreal, glow, setGlow, 1)
    DOT_PROP(qreal, middle, setMiddle, 0)
    DOT_PROP(qreal, from, setFrom, 0)
    DOT_PROP(qreal, span, setSpan, 1)
    DOT_PROP(qreal, upTo, setUpTo, 1)
    DOT_PROP(QPointF, above, setAbove, QPointF())   // shares of the height: dark until x, full from y on
    DOT_PROP(QPointF, below, setBelow, QPointF())   // full until x, dark from y on
    DOT_PROP(QRectF, hole, setHole, QRectF())       // an ellipse without light, in units of the page
    DOT_PROP(qreal, soft, setSoft, 40)
    DOT_PROP(qreal, radius, setRadius, 0)
    void paint(QPainter* p) override;
protected:
    void redo() override;
    void timerEvent(QTimerEvent* e) override;
    void componentComplete() override;
private:
    using Ink = std::array<float, 9>;
    Ink wanted() const;
    void settle();
    QBasicTimer timer_;
    QElapsedTimer clock_;
    double t_{6.2};
    float life_{-1}, push_{1};
    Ink ink_{};
    bool set_{false};
    QImage page_;
    int stampPitch_{0};
    std::vector<uchar> stamps_;
    std::vector<float> lit_, mask_;
};

void registerDots(const char* uri);
