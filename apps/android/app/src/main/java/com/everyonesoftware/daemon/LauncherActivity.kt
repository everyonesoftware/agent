package com.everyonesoftware.daemon

import android.app.Activity
import android.content.Intent
import android.os.Bundle

/** Keep the workspace in a separate task so disabling its old launcher alias cannot close it. */
class LauncherActivity : Activity() {
 override fun onCreate(savedInstanceState: Bundle?) {
  super.onCreate(savedInstanceState)
  startActivity(Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
  finish()
 }
}
