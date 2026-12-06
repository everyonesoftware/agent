pluginManagement { repositories { google(); mavenCentral(); gradlePluginPortal() } }
dependencyResolutionManagement {
 repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
 repositories {
  exclusiveContent {
   forRepository { maven { url = uri("https://everyonesoftware.github.io/android-common-maven/maven2/") } }
   filter { includeModule("net.everyonesoftware.android", "launcher-icons") }
  }
  google()
  mavenCentral()
 }
}
rootProject.name = "Daemon"
include(":app")
