<template>
  <div class="full-layout">
    <iframe
      :src="src"
      class="traces-iframe"
      frameborder="0"
      allowfullscreen
      @load="onLoad"
    ></iframe>

    <div class="loading-box" v-if="loading">
      <div class="box">
        <div class="container">
          <div class="tree">
            <div class="branch" style="--x: 0">
              <span style="--i: 0"></span>
              <span style="--i: 1"></span>
              <span style="--i: 2"></span>
              <span style="--i: 3"></span>
            </div>
            <div class="branch" style="--x: 1">
              <span style="--i: 0"></span>
              <span style="--i: 1"></span>
              <span style="--i: 2"></span>
              <span style="--i: 3"></span>
            </div>
            <div class="branch" style="--x: 2">
              <span style="--i: 0"></span>
              <span style="--i: 1"></span>
              <span style="--i: 2"></span>
              <span style="--i: 3"></span>
            </div>
            <div class="branch" style="--x: 3">
              <span style="--i: 0"></span>
              <span style="--i: 1"></span>
              <span style="--i: 2"></span>
              <span style="--i: 3"></span>
            </div>
            <div class="stem">
              <span style="--i: 0"></span>
              <span style="--i: 1"></span>
              <span style="--i: 2"></span>
              <span style="--i: 3"></span>
            </div>
            <span class="shadow"></span>
          </div>
        </div>
        <span class="loading-text">配置加载中...</span>
      </div>
    </div>
  </div>
</template>
<script setup lang="ts" name="traces">
const loading = ref(true);

let gateway = "http://127.0.0.1:6555";
if (!import.meta.env.PROD) {
  gateway = import.meta.env.VITE_APP_API_GATEWAY;
} else {
  gateway = import.meta.env.VITE_APP_API_GATEWAY;
}
const src = `${gateway}/jaeger/`;

function onLoad() {
  loading.value = false;
}
</script>
<style lang="scss" scoped>
.traces-iframe {
  width: 100%;
  height: 100%;
  border: 0;
  display: block;
}

.loading-box {
  position: absolute;
  inset: 0;
  z-index: 1;
  display: flex;
  justify-content: center;
  align-items: center;
  background: #fff;

  .box {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
  }

  .loading-text {
    font-size: 14px;
    color: #8d8d8d;
    margin-top: 60px;
  }

  .container {
    width: 100%;
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .tree {
    position: relative;
    width: 50px;
    height: 50px;
    transform-style: preserve-3d;
    transform: rotateX(-20deg) rotateY(30deg);
    animation: treeAnimate 5s linear infinite;
  }

  @keyframes treeAnimate {
    0% {
      transform: rotateX(-20deg) rotateY(360deg);
    }

    100% {
      transform: rotateX(-20deg) rotateY(0deg);
    }
  }

  .tree div {
    position: absolute;
    top: -50px;
    left: 0;
    width: 100%;
    height: 100%;
    transform-style: preserve-3d;
    transform: translateY(calc(25px * var(--x))) translateZ(0px);
  }

  .tree div.branch span {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: linear-gradient(90deg, #69c069, #77dd77);
    clip-path: polygon(50% 0%, 0% 100%, 100% 100%);
    border-bottom: 5px solid #00000019;
    transform-origin: bottom;
    transform: rotateY(calc(90deg * var(--i))) rotateX(30deg) translateZ(28.5px);
  }

  .tree div.stem span {
    position: absolute;
    top: 110px;
    left: calc(50% - 7.5px);
    width: 15px;
    height: 50%;
    background: linear-gradient(90deg, #bb4622, #df7214);
    border-bottom: 5px solid #00000019;
    transform-origin: bottom;
    transform: rotateY(calc(90deg * var(--i))) translateZ(7.5px);
  }

  .shadow {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: rgba(0, 0, 0, 0.4);
    filter: blur(20px);
    transform-style: preserve-3d;
    transform: rotateX(90deg) translateZ(-65px);
  }
}
</style>
