// SPDX-License-Identifier: GPL-3.0-only
// 11.5: unpacks the meshes of pads.js (studio/pads3d/mesh.py pack/encode):
// every number is three base-64 characters.
.pragma library

var ALPHA = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
var table = null

function ints(s) {
    if (!table) {
        table = new Int32Array(128)
        for (var k = 0; k < 64; k++) table[ALPHA.charCodeAt(k)] = k
    }
    var n = s.length / 3, out = new Array(n)
    for (var i = 0, j = 0; i < n; i++, j += 3)
        out[i] = (table[s.charCodeAt(j)] << 12) | (table[s.charCodeAt(j + 1)] << 6) | table[s.charCodeAt(j + 2)]
    return out
}

function ints2(s) {
    ints("")
    var n = s.length / 2, out = new Array(n)
    for (var i = 0, j = 0; i < n; i++, j += 2)
        out[i] = (table[s.charCodeAt(j)] << 6) | table[s.charCodeAt(j + 1)]
    return out
}

// positions are in 1/50 mm, normals in 1/2048
function vecs(s, scale) {
    var a = ints(s), n = a.length / 3, out = new Array(n)
    for (var i = 0, j = 0; i < n; i++, j += 3)
        out[i] = Qt.vector3d((a[j] - 32768) * scale, (a[j + 1] - 32768) * scale, (a[j + 2] - 32768) * scale)
    return out
}

function positions(part) { return vecs(part.p, 0.02) }
function normals(part) {
    var a = ints2(part.n), n = a.length / 3, out = new Array(n), k = 1 / 2047.5
    for (var i = 0, j = 0; i < n; i++, j += 3)
        out[i] = Qt.vector3d(a[j] * k - 1, a[j + 1] * k - 1, a[j + 2] * k - 1)
    return out
}
function indexes(part) { return ints(part.i) }
