// SPDX-License-Identifier: GPL-3.0-only
// Build step only. Markers are replaced with process-local values in memory.
const fs=require('node:fs')
const code=require('./player.cjs').buildPlayer(51427,'3'.repeat(64))
const marker='(51427,"'+'3'.repeat(64)+'",state=>'
if(code.split(marker).length!==2) throw Error('bridge signature')
fs.writeFileSync(process.argv[2],code.replace(marker,'(__VEYRA_PORT__,"__VEYRA_SECRET__",state=>'))
