pipeline {
  agent any

  stages {
    stage('Set Build Info') {
      steps {
        script {
          def timeWIB = sh(script: "TZ='Asia/Jakarta' date '+%Y-%m-%d %H:%M:%S'", returnStdout: true).trim()
          currentBuild.displayName = "#${BUILD_NUMBER} - ${timeWIB} WIB"
          currentBuild.description = "Build pada ${timeWIB} WIB"
        }
      }
    }

    stage('Prepare Env') {
      steps {
        script {
          def branch = env.BRANCH_NAME ?: 'dev'

          if (branch == 'production') {
            env.SSH_HOST_CRED = 'ssh-host-prod-itinerary'
          } else if (branch == 'staging') {
            env.SSH_HOST_CRED = 'ssh-host-staging'
          } else {
            env.SSH_HOST_CRED = 'ssh-host-dev'
          }
        }
      }
    }

    
    stage('Deploy') {
      steps {
        withCredentials([
          string(credentialsId: "${env.SSH_HOST_CRED}", variable: 'SSH_HOST'),
        ]) {
            script {
                def deployScript = ''
                def shouldDeploy = true

                if (env.BRANCH_NAME == 'production') {
                    deployScript = '/home/pramuka/cicd/production/deploy-be-itinerary-ai.production.sh'
                } else if (env.BRANCH_NAME == 'staging') {
                    deployScript = '/home/pramuka/cicd/staging/deploy-be-itinerary-ai.staging.sh'
                } else if (env.BRANCH_NAME == 'dev') {
                    deployScript = '/home/pramuka/cicd/dev/deploy-be-itinerary-ai.dev.sh'
                } else {
                  shouldDeploy = false
                }

                if (shouldDeploy) {   
                  echo "Running deploy script: ${deployScript}"

                  sshagent(['github-ssh']) {
                      sh """
                      ssh -p 2244 pramuka@${SSH_HOST} "bash ${deployScript}"
                      """
                  }
                }
            }
        }
        
      }
    }
  }

  post {
    always {
      echo 'Cleaning workspace'
      cleanWs()
    }

    success {
      echo 'Build succeeded!'
    }

    failure {
      echo 'Build failed!'
    }
  }
}
