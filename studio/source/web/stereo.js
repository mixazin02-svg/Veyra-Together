// Fixed 48 kHz stereo ring. Limit latency on stalls and start with 20 ms of PCM.
class StereoInput extends AudioWorkletProcessor {
  constructor() {
    super()
    this.ring = new Int16Array(9600)
    this.pos = 0
    this.size = 0
    this.live = false
    this.port.onmessage = ({ data }) => {
      const samples = new Int16Array(data)
      if (samples.length % 2) return
      for (const sample of samples) {
        this.ring[(this.pos + this.size) % 9600] = sample
        if (this.size === 9600) this.pos = (this.pos + 1) % 9600
        else this.size++
      }
      if (this.size > 7680) {
        this.pos = (this.pos + this.size - 2880) % 9600
        this.size = 2880
      }
      if (this.size >= 1920) this.live = true
    }
  }
  process(_, out) {
    const [l, r] = out[0]
    if (!this.live || !r) return true
    for (let i = 0; i < l.length; i++) {
      if (!this.size) {
        this.live = false
        break
      }
      l[i] = this.ring[this.pos] / 32768
      r[i] = this.ring[this.pos + 1] / 32768
      this.pos = (this.pos + 2) % 9600
      this.size -= 2
    }
    return true
  }
}
registerProcessor('stereo-input', StereoInput)
