<template>
  <nav>
    <router-link to="/">Home</router-link>
    <router-link to="/admin">Admin</router-link>
  </nav>
</template>

<style scoped>
nav {
  margin-bottom: 16px;
  font-size: 14px;
  display: flex;
  gap: 16px;
}

nav a {
  color: #ffffff;
  text-decoration: none;
}

nav a:hover,
nav a.router-link-active {
  text-decoration: underline;
}
</style>
