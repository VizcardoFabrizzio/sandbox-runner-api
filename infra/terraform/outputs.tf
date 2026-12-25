output "vm_name" {
  description = "Name of the libvirt domain"
  value       = libvirt_domain.vm.name
}

output "vm_ip" {
  description = "Static IP address reserved for the VM"
  value       = var.vm_ip
}

output "ssh_command" {
  description = "SSH command to connect as the Ansible user"
  value       = "ssh -i ~/.ssh/sandbox_vm ansible@${var.vm_ip}"
}
