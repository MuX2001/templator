<template>
  <article class="slidev-layout paper grid-figures">
    <header><slot name="heading" /></header>
    <div class="columns">
      <div><slot /></div>
      <div><slot name="right" /></div>
    </div>
  </article>
</template>
