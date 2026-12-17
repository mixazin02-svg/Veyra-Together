// SPDX-License-Identifier: GPL-3.0-only
// 11.5: one 3D gamepad from pads.js. Buttons sink and light up, sticks tilt
// and triggers turn with the live state of padview.go ({ b, ax, lt, rt }).
import QtQuick
import QtQuick3D
import QtQuick3D.Helpers
import "decode.js" as D

Node {
    id: pp
    property var pad: null
    property var st: null
    property var paint: ({})      // material key -> color
    property color accent: "#3d7bff"
    property color light: accent  // the light strip
    property bool live: true

    function level(role) {
        if (!pp.st || !pp.live || role < 0 || role > 15) return 0
        if (role === 6) return pp.st.lt || 0
        if (role === 7) return pp.st.rt || 0
        return (pp.st.b >> role) & 1
    }
    function axis(i) { return pp.st && pp.live && pp.st.ax ? pp.st.ax[i] || 0 : 0 }

    Repeater3D {
        model: pp.pad ? pp.pad.parts : []
        delegate: Node {
            id: part
            required property var modelData
            readonly property var d: modelData
            readonly property real on: pp.level(d.role)
            readonly property bool lit: on > 0.04 && (d.kind === "button" || d.kind === "trigger" || d.kind === "stick")
            readonly property vector3d base: Qt.vector3d(d.o[0], d.o[1], d.o[2])
            readonly property real sink: d.kind === "button" ? (d.press || 1) * on : 0
            position: d.kind === "button" ? base.minus(Qt.vector3d(d.dir[0], d.dir[1], d.dir[2]).times(sink)) : base
            eulerRotation: d.kind === "stick" ? Qt.vector3d(pp.axis(d.ax[1]) * 17, pp.axis(d.ax[0]) * 17, 0)
                         : d.kind === "trigger" ? Qt.vector3d((d.angle || -20) * on, 0, 0) : Qt.vector3d(0, 0, 0)
            Behavior on position { enabled: !part.lit; Vector3dAnimation { duration: 120; easing.type: Easing.OutQuad } }
            Model {
                geometry: ProceduralMesh {
                    positions: D.positions(part.d)
                    normals: D.normals(part.d)
                    indexes: D.indexes(part.d)
                }
                materials: PrincipledMaterial {
                    readonly property string key: part.d.mat === "glyph" && pp.paint["glyph" + part.d.role] ? "glyph" + part.d.role : part.d.mat
                    baseColor: pp.paint[key] || "#888"
                    roughness: key === "shell" ? (pp.paint.shellRough !== undefined ? pp.paint.shellRough : 0.42)
                             : key === "core" ? 0.55 : key === "face" ? 0.22 : key === "stickTop" ? 0.78 : key === "light" ? 0.3 : 0.5
                    metalness: 0
                    clearcoatAmount: key === "shell" || key === "face" ? 0.35 : 0
                    clearcoatRoughnessAmount: 0.25
                    specularAmount: key === "stickTop" ? 0.15 : 0.5
                    emissiveFactor: key === "light" ? Qt.vector3d(pp.light.r * 0.9, pp.light.g * 0.9, pp.light.b * 0.9)
                                  : part.lit ? Qt.vector3d(pp.accent.r * 0.55 * part.on, pp.accent.g * 0.55 * part.on, pp.accent.b * 0.55 * part.on)
                                  : Qt.vector3d(0, 0, 0)
                }
            }
        }
    }
}
