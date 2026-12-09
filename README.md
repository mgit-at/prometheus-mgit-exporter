prometheus-mgit-exporter
========================

A collection of useful monitoring for [Prometheus][1] by mgIT GmbH.

[1]: https://prometheus.io/

Available Checks
----------------

Each check must be enabled in the configuration file individually. The following
checks are currently available:

### **certfile** ###

Walks certain directories (like ``/etc/ssl``, globbing configureable) and exports the "not after" field of all certificates found.

**Parameters**:

- ``enable`` (bool): activate or deactivate this check
- ``globs`` ([]string): globbing patterns
- ``exclude_system`` (bool): exclude certs in ``/etc/ssl/certs/`` if set to true

### **mcelog** ###

Reports the size of the machine exception log indicating hardware errors.

**Parameters:**

- ``enable`` (bool): activate or deactivate this check
- ``path`` (string): path to the mcelog (default: ``/var/log/mcelog``)

### **ptheartbeat** ###

Reports the replication lag via the pt-heartbeat command and indicates whether it has been collected successfully or not.

**Parameters:**
  - ``enable`` (bool): activate or deactivate this check
  - ``database`` (string): database parameter in the pt-heartbeat command (default: ``system``)
  - ``table`` (string): table parameter in the pt-heartbeat command (default: ``pt_heartbeat``)
  - ``defaultsFile`` (string): MySQL client credentials and settings (default: ``/etc/mysql/debian.cnf``)
  - ``masterId`` (int): master-server-id in the pt-heartbeat command

### **fstab** ###

Reports for network file systems (NFS) whether the nofail flag is used, so the NFS does not hinder the booting process. Moreover it reports wheter the fstab information was collected successfully.

**Parameters:**
  - ``enable`` (bool): activate or deactivate this check

### **binlog** ###

Reports if all binlog files used by MySQL are available.

**Parameters:**
  - ``enable`` (bool): activate or deactivate this check
  - ``path`` (string): path to the binlog directory (default: ``/var/log/mysql``)

### **rasdaemon** ###

Reports the size of the mc-event log. 

**Parameters:**
  - ``enable`` (bool): activate or deactivate this check
  - ``path`` (string): path to the mc-event log (default: ``/var/lib/rasdaemon/ras-mc_event.db``)

### **elk** ###

Reports the number of ELK (elasticsearch) indices that are on a node longer than a given time duration. Usually these are indices that should have been moved from hot to cold storage but haven't.

**Parameters:**
  - ``enable`` (bool): activate or deactivate this check
  - ``duration`` (string): the duration after which the indices should have been moved (default: ``170h``)
  - ``node`` (string): the name of the node (default: ``hot``)

### **exec** ###

Runs your own executables (e.g collecting additional information, restarting a service etc) via the endpoint ``/exec/<id>``. If the executable is already running, no additional processes will be spawned. All executables will be killed after the specified timeout forcefully.

**Parameters:**

  - ``enable`` (bool): activate or deactivate this check
  - ``scripts`` (map[string]CmdOptions): configure your scripts with an id and options
    - ``id`` (string): a unique identifier for your script as string
      - ``command`` ([]string): command or path executable with arguments
      - ``dir`` (string): directory where the executable will be run (default: current working directory)
      - ``timeout`` (string): timeout for your scripts (default: ``5s``)

### **crypt** ###

Reports if there exist static disk encryption keys, manual input is required for encryption and the luks key slots that are in use.

**Parameters:**
  - ``enable`` (bool): activate or deactivate this check

Configuration
-------------

This is an example configuration file with all checks enabled:

    {
      "listen": ":9328",
      "certfile": {
        "enable": true,
        "globs": [
          "/etc/ssl/**/*.pem",
          "/etc/ssl/**/*.crt"
        ],
        "exclude_system": true
      },
      "mcelog": {
        "enable": true,
        "path": "/var/log/mcelog"
      },
      "ptheartbeat": {
        "enable": true,
        "database": "system",
        "table": "pt_heartbeat",
        "defaultsFile": "/etc/mysql/debian.cnf",
        "masterId": 0
      },
      "fstab": {
        "enable": true,
      },
      "binlog": {
        "enable": true,
        "path": "var/log/mysql"
      },
      "rasdaemon": {
        "enable": true,
        "path": "/var/lib/rasdaemon/ras-mc_event.db"
      },
      "elk": {
        "enable": true,
        "duration": "170h",
        "node": "hot",
      }
      "exec": {
        "enable": true,
        "scripts": {
          "performance": {
            "command": ["./opt/check_performance.sh"],
            "timeout": "5s"
          }
        }
      }
    }

Releases
--------

Every Monday a scheduled pipeline tags the next patch version if anything that
ends up in the package changed; a daily one does so early if master fixes a
critical or high finding of the current release.

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/).
A ``feat`` commit, or a breaking one (``!`` or ``BREAKING CHANGE:``), stops the
automatic tagging: the job turns orange and the minor (``vX.Y.0``) or major
(``vX.0.0``) release has to be tagged by hand. The weekly patch releases then
continue from that tag. Changes to the configuration are ``feat`` if old
configurations keep working, breaking otherwise.

License
-------

prometheus-mgit-exporter is distributed under the Apache License.
See LICENSE for details.

> Copyright 2021 mgIT GmbH.
>
> Licensed under the Apache License, Version 2.0 (the "License");
> you may not use this file except in compliance with the License.
> You may obtain a copy of the License at
>
>     http://www.apache.org/licenses/LICENSE-2.0
>
> Unless required by applicable law or agreed to in writing, > software
> distributed under the License is distributed on an "AS IS" BASIS,
> WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
> See the License for the specific language governing permissions and
> limitations under the License.

