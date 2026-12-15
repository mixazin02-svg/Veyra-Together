// SPDX-License-Identifier: GPL-3.0-only
#pragma once
#include <QString>
class QAction;
class QObject;
namespace veyra::link {
QAction* createAction(QObject* parent);
QString guestCall(const QString& json);
}
