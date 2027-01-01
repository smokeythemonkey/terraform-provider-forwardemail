resource "forwardemail_sieve_script" "move_to_jarvis" {
  domain_name = "stark.com"
  alias_name  = "tony"
  name        = "move_to_jarvis"

  content = <<-EOT
    require ["fileinto"];

    if header :contains "from" "jarvis@stark.com" {
      fileinto "Jarvis";
    }
  EOT

  description = "File mail from Jarvis into the Jarvis folder"
}
