const fs = require('fs');
const os = require('os');
const path = require('path');

function loadEnvFile(filePath) {
  const env = {};
  if (!fs.existsSync(filePath)) {
    return env;
  }
  const content = fs.readFileSync(filePath, 'utf8');
  for (const raw of content.split(/\r?\n/)) {
    let line = raw.trim();
    if (!line || line.startsWith('#')) {
      continue;
    }
    if (line.startsWith('export ')) {
      line = line.slice(7).trim();
    }
    const eqIdx = line.indexOf('=');
    if (eqIdx <= 0) {
      continue;
    }
    const key = line.slice(0, eqIdx).trim();
    let value = line.slice(eqIdx + 1).trim();
    if (
      (value.startsWith("'") && value.endsWith("'") && value.length >= 2) ||
      (value.startsWith('"') && value.endsWith('"') && value.length >= 2)
    ) {
      value = value.slice(1, -1);
      if (raw.trim().includes(`'\\''`)) {
        value = value.replace(/'\\''/g, "'");
      }
    }
    env[key] = value;
  }
  return env;
}

const envFilePath = process.env.SEWERP_ENV_FILE || path.join(os.homedir(), '.sewerp.env');

module.exports = {
  apps: [
    {
      name: 'sewerp-backend',
      script: '/var/www/sewerp/backend/sewerp-app',
      cwd: '/var/www/sewerp/backend',
      exec_mode: 'fork',
      instances: 1,
      autorestart: true,
      max_memory_restart: '256M',
      env: loadEnvFile(envFilePath),
      // Backend melakukan graceful shutdown sampai 10 detik (Fiber ShutdownWithTimeout).
      kill_timeout: 15000,
      exp_backoff_restart_delay: 100,
      time: true,
    },
  ],
};
