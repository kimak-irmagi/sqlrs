EXISTS(SELECT 1 FROM prepare_liquibase_job_cancellations request
JOIN prepare_jobs j ON j.job_id=request.job_id
JOIN liquibase_job_bindings binding ON binding.job_id=j.job_id
JOIN prepare_liquibase_cache_selections sel ON sel.job_id=j.job_id
JOIN prepare_clones clone ON clone.clone_id=OLD.clone_id AND clone.job_id=j.job_id
JOIN prepare_liquibase_session_disposals d ON d.session_id=OLD.session_id
WHERE request.job_id=OLD.job_id AND j.status='running' AND j.prepare_kind='lb' AND j.purpose='prepare' AND j.plan_only=0
AND binding.execution_fingerprint=OLD.execution_fingerprint
AND NOT EXISTS(SELECT 1 FROM prepare_liquibase_job_finalizations f WHERE f.job_id=j.job_id)
AND sel.successor_session_id=OLD.session_id AND sel.transferred_at IS NOT NULL AND sel.released_at IS NULL
AND sel.worker_generation=OLD.worker_generation AND sel.target_state_id=OLD.start_id AND OLD.start_kind='state'
AND OLD.cursor_state_id=OLD.start_id AND clone.db_runtime_id IS NULL
AND d.reason='proven_nonstart' AND d.nonstart_basis='session_uninvoked' AND d.authority_ref=OLD.session_id
AND d.runner_id IS NULL AND d.db_runtime_id IS NULL AND d.requested_at=NEW.retired_at
AND d.db_absent_at=NEW.retired_at AND d.runner_absent_at=NEW.retired_at AND d.nonstart_observed_at=NEW.retired_at
AND NOT EXISTS(SELECT 1 FROM managed_runtime_operations op
WHERE substr(replace(op.target_path,char(92),'/'),-length('/'||clone.clone_ref))='/'||clone.clone_ref))
