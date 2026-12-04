# Local operations

## Storage and recovery
The default Compose project is named `hypnoshroom`. It keeps PostgreSQL data in `hypnoshroom_pg-data` and raw S3 data in `hypnoshroom_raw-data`. Back up both at one consistent stop point. Keep the backup private and retain the Compose file, source revision, image IDs and credentials separately. These physical backups assume compatible images, architecture and PostgreSQL major version at restore.

The following cold backup creates a new directory in the current checkout's parent. It requires local Docker access and temporary downtime.

```sh
backup_dir=$(mktemp -d ../hypnoshroom-backup.XXXXXX)
docker volume inspect hypnoshroom_pg-data hypnoshroom_raw-data >/dev/null
docker compose stop
docker compose images > "$backup_dir/images.txt"
docker run --rm -v hypnoshroom_pg-data:/volume:ro alpine:3.23 tar -C /volume -czf - . > "$backup_dir/postgres.tar.gz"
docker run --rm -v hypnoshroom_raw-data:/volume:ro alpine:3.23 tar -C /volume -czf - . > "$backup_dir/raw.tar.gz"
gzip -t "$backup_dir/postgres.tar.gz" "$backup_dir/raw.tar.gz"
docker compose start
```

Run each command only after the preceding operation succeeds. If a backup fails, retain the original volumes, restart the stack and retry the backup. For a restore rehearsal use a fresh project name and empty volumes, with the original project stopped so its loopback ports are free. Supply the backed-up environment. With `backup_dir` set to the backup path:

```sh
restore_project=hypnoshroom-recovery-$(date +%s)
docker compose -p "$restore_project" create
docker run --rm -i -v "${restore_project}_pg-data:/volume" alpine:3.23 tar -C /volume -xzf - < "$backup_dir/postgres.tar.gz"
docker run --rm -i -v "${restore_project}_raw-data:/volume" alpine:3.23 tar -C /volume -xzf - < "$backup_dir/raw.tar.gz"
docker compose -p "$restore_project" start
python3 infrastructure/smoke.py
```

Verify a retained live filing’s raw digest and accession after the fixture smoke check. Migrations take an advisory lock so API and worker startup can race safely. The worker holds a separate advisory lock for its lifetime. It uploads originals before committing normalized facts and job success in one DB transaction. An interrupted transaction can leave an unreferenced content-addressed object, which a repeated import can reuse.
